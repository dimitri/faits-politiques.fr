package macro

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"

	"github.com/faits-politiques/faits-politiques/internal/archive"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Working time in Europe and in the OECD. Full-time-equivalent series are left
// out on purpose: they count nobody's actual working time. What is loaded are
// totals (hours, persons, population), ratios computed by the publishers, and
// averages observed by the Labour Force Survey, full time and part time apart.

var SourceWorkingTimeEurostat = archive.Source{
	Slug:        "eurostat-working-time",
	Label:       "Eurostat — heures travaillées, emploi, population, productivité horaire",
	Publisher:   "Eurostat",
	Tier:        "PRIMARY_OFFICIAL",
	License:     "Creative Commons Attribution 4.0 (CC BY 4.0)",
	ReuseClass:  "ATTRIBUTION",
	Attribution: "Eurostat (nama_10_a10_e, nama_10_pe, nama_10_lp_ulc, nama_10_pc, lfsa_ewhun2, lfsa_ewhan2, lfsa_eppga)",
	Cadence:     "annuelle",
	Notes: "Comptes nationaux (concept intérieur) pour les heures et l'emploi ; enquête sur les forces de " +
		"travail pour les durées hebdomadaires et la part du temps partiel. Aucune série en équivalent temps plein.",
}

var SourceWorkingTimeOECD = archive.Source{
	Slug:        "oecd-hours-worked",
	Label:       "OCDE — durée annuelle moyenne effectivement travaillée par personne en emploi",
	Publisher:   "OCDE",
	Tier:        "PRIMARY_OFFICIAL",
	License:     "Creative Commons Attribution 4.0 (CC BY 4.0)",
	ReuseClass:  "ATTRIBUTION",
	Attribution: "OCDE, Average annual hours actually worked per worker (DSD_HW@DF_AVG_ANN_HRS_WKD)",
	Cadence:     "annuelle",
	Notes: "L'OCDE indique que ces données servent à suivre les évolutions et que les comparaisons de niveau " +
		"entre pays pour une année donnée sont imparfaites, les sources nationales différant.",
}

const eurostatData = "https://ec.europa.eu/eurostat/api/dissemination/statistics/1.0/data/"

// Countries kept from the Eurostat series: the EU aggregate and its members.
var workingTimeGeos = []string{"EU27_2020", "AT", "BE", "BG", "HR", "CY", "CZ", "DK", "EE", "FI", "FR",
	"DE", "EL", "HU", "IE", "IT", "LV", "LT", "LU", "MT", "NL", "PL", "PT", "RO", "SK", "SI", "ES", "SE"}

// lfs builds the query of a Labour Force Survey weekly-hours average.
func lfs(dataset, status, worktime string) string {
	return dataset + "?sex=T&age=Y15-64&nace_r2=TOTAL&unit=HR&wstatus=" + status + "&worktime=" + worktime
}

var workingTimeSeries = []struct{ series, query string }{
	{"hours_worked_thousand", "nama_10_a10_e?na_item=EMP_DC&unit=THS_HW&nace_r2=TOTAL"},
	{"persons_employed_thousand", "nama_10_a10_e?na_item=EMP_DC&unit=THS_PER&nace_r2=TOTAL"},
	{"population_thousand", "nama_10_pe?na_item=POP_NC&unit=THS_PER"},
	{"productivity_hour_pps", "nama_10_lp_ulc?na_item=NLPR_HW&unit=PC_EU27_2020_MPPS_CP"},
	{"productivity_hour_real_index", "nama_10_lp_ulc?na_item=RLPR_HW&unit=I15"},
	{"gdp_head_pps", "nama_10_pc?na_item=B1GQ&unit=PC_EU27_2020_HAB_MPPS_CP"},
	{"weekly_hours_usual_full_time", lfs("lfsa_ewhun2", "SAL", "FT")},
	{"weekly_hours_usual_part_time", lfs("lfsa_ewhun2", "SAL", "PT")},
	{"weekly_hours_usual_self_employed", lfs("lfsa_ewhun2", "SELF", "TOTAL")},
	{"weekly_hours_actual_full_time", lfs("lfsa_ewhan2", "SAL", "FT")},
	{"weekly_hours_actual_part_time", lfs("lfsa_ewhan2", "SAL", "PT")},
	{"part_time_share", "lfsa_eppga?sex=T&age=Y15-64"},
}

type workingTimeRow struct {
	series, geo, label string
	year               int
	value              float64
	flag               string
}

// decodeWorkingTime reads a JSON-stat cube with the observation flags, keeping
// the geo and year of each value. Every other dimension must have been pinned
// to a single code by the query.
func decodeWorkingTime(series string, b []byte) ([]workingTimeRow, error) {
	var js struct {
		jsonStatPoverty
		Status map[string]string `json:"status"`
	}
	if err := json.Unmarshal(b, &js); err != nil {
		return nil, err
	}
	if len(js.Error) > 0 {
		return nil, fmt.Errorf("Eurostat : %s", js.Error[0].Label)
	}
	if len(js.ID) < 2 || len(js.ID) != len(js.Size) || js.ID[len(js.ID)-2] != "geo" || js.ID[len(js.ID)-1] != "time" {
		return nil, fmt.Errorf("unexpected dimensions %v", js.ID)
	}
	for i, id := range js.ID[:len(js.ID)-2] {
		if js.Size[i] != 1 {
			return nil, fmt.Errorf("dimension %q not pinned to one code (%d values)", id, js.Size[i])
		}
	}
	geo, years := js.Dimension["geo"].Category, js.Dimension["time"].Category.Index
	n := js.Size[len(js.Size)-1]
	var rows []workingTimeRow
	for code, g := range geo.Index {
		if !slices.Contains(workingTimeGeos, code) {
			continue
		}
		for y, t := range years {
			key := strconv.Itoa(g*n + t)
			v := js.Value[key]
			if v == nil {
				continue
			}
			year, err := strconv.Atoi(y)
			if err != nil {
				return nil, fmt.Errorf("year %q", y)
			}
			rows = append(rows, workingTimeRow{series, code, geo.Label[code], year, *v, js.Status[key]})
		}
	}
	return rows, nil
}

// decodeOECDHours reads the SDMX CSV of average annual hours per worker: all
// persons in employment, and employees alone.
func decodeOECDHours(b []byte) ([]workingTimeRow, error) {
	r := csv.NewReader(bytes.NewReader(b))
	header, err := r.Read()
	if err != nil {
		return nil, err
	}
	col := map[string]int{}
	for i, name := range header {
		col[name] = i
	}
	for _, name := range []string{"REF_AREA", "Reference area", "WORKER_STATUS", "TIME_PERIOD", "OBS_VALUE", "OBS_STATUS"} {
		if _, ok := col[name]; !ok {
			return nil, fmt.Errorf("OECD CSV: column %q missing", name)
		}
	}
	series := map[string]string{"_T": "oecd_annual_hours", "ICSE93_1": "oecd_annual_hours_employees"}
	var rows []workingTimeRow
	for {
		rec, err := r.Read()
		if err == io.EOF {
			return rows, nil
		}
		if err != nil {
			return nil, err
		}
		s, ok := series[rec[col["WORKER_STATUS"]]]
		if !ok || rec[col["OBS_VALUE"]] == "" {
			continue
		}
		year, err := strconv.Atoi(rec[col["TIME_PERIOD"]])
		if err != nil {
			return nil, err
		}
		v, err := strconv.ParseFloat(rec[col["OBS_VALUE"]], 64)
		if err != nil {
			return nil, err
		}
		flag := map[string]string{"B": "b", "P": "p", "E": "e"}[rec[col["OBS_STATUS"]]]
		rows = append(rows, workingTimeRow{s, rec[col["REF_AREA"]], rec[col["Reference area"]], year, v, flag})
	}
}

// IngestWorkingTime loads core.working_time from Eurostat and the OECD.
func IngestWorkingTime(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive) error {
	eurostat := func(srcID, runID int64) ([]workingTimeRow, error) {
		var all []workingTimeRow
		for _, s := range workingTimeSeries {
			url := eurostatData + s.query + "&format=JSON&lang=FR&sinceTimePeriod=2000"
			d, err := arch.Fetch(ctx, srcID, runID, url, ".json")
			if err != nil {
				return nil, fmt.Errorf("%s: %w", s.series, err)
			}
			b, err := os.ReadFile(d.Path)
			if err != nil {
				return nil, err
			}
			rows, err := decodeWorkingTime(s.series, b)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", s.series, err)
			}
			if len(rows) == 0 {
				return nil, fmt.Errorf("%s: no value decoded", s.series)
			}
			all = append(all, rows...)
		}
		return all, nil
	}
	oecd := func(srcID, runID int64) ([]workingTimeRow, error) {
		url := "https://sdmx.oecd.org/public/rest/data/OECD.ELS.SAE,DSD_HW@DF_AVG_ANN_HRS_WKD,1.0/all" +
			"?startPeriod=2000&format=csvfilewithlabels"
		d, err := arch.Fetch(ctx, srcID, runID, url, ".csv")
		if err != nil {
			return nil, err
		}
		b, err := os.ReadFile(d.Path)
		if err != nil {
			return nil, err
		}
		rows, err := decodeOECDHours(b)
		if err == nil && len(rows) == 0 {
			err = fmt.Errorf("no value decoded")
		}
		return rows, err
	}
	if err := ingestWorkingTimeSource(ctx, pool, arch, SourceWorkingTimeEurostat, eurostat); err != nil {
		return err
	}
	return ingestWorkingTimeSource(ctx, pool, arch, SourceWorkingTimeOECD, oecd)
}

// ingestWorkingTimeSource replaces, by MERGE, the rows owned by one source.
func ingestWorkingTimeSource(ctx context.Context, pool *pgxpool.Pool, arch *archive.Archive,
	src archive.Source, load func(srcID, runID int64) ([]workingTimeRow, error)) error {
	srcID, err := arch.EnsureSource(ctx, src)
	if err != nil {
		return err
	}
	runID, err := arch.StartRun(ctx, srcID, ConnectorVersion)
	if err != nil {
		return err
	}
	fail := func(err error) error {
		err = fmt.Errorf("%s: %w", src.Slug, err)
		arch.EndRun(ctx, runID, "FAILED", nil, err.Error())
		return err
	}
	rows, err := load(srcID, runID)
	if err != nil {
		return fail(err)
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fail(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `
		CREATE TEMP TABLE tmp_working_time (
			series text, geo_code text, geo_label text, year int, value numeric, flag text
		) ON COMMIT DROP`); err != nil {
		return fail(err)
	}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"tmp_working_time"},
		[]string{"series", "geo_code", "geo_label", "year", "value", "flag"},
		pgx.CopyFromSlice(len(rows), func(i int) ([]any, error) {
			r := rows[i]
			return []any{r.series, r.geo, r.label, r.year, r.value, r.flag}, nil
		})); err != nil {
		return fail(err)
	}
	ct, err := tx.Exec(ctx, `
		MERGE INTO core.working_time AS tgt
		USING tmp_working_time AS src
		ON tgt.series = src.series AND tgt.geo_code = src.geo_code AND tgt.year = src.year
		WHEN MATCHED AND (tgt.geo_label, tgt.value, tgt.flag, tgt.source_id)
		                  IS DISTINCT FROM (src.geo_label, src.value, src.flag, $1::bigint) THEN
		    UPDATE SET geo_label = src.geo_label, value = src.value, flag = src.flag, source_id = $1
		WHEN NOT MATCHED BY TARGET THEN
		    INSERT (series, geo_code, geo_label, year, value, flag, source_id)
		    VALUES (src.series, src.geo_code, src.geo_label, src.year, src.value, src.flag, $1)
		WHEN NOT MATCHED BY SOURCE AND tgt.source_id = $1 THEN DELETE`, srcID)
	if err != nil {
		return fail(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fail(err)
	}
	arch.EndRun(ctx, runID, "SUCCESS", map[string]any{"rows": len(rows), "changed": ct.RowsAffected()}, "")
	fmt.Printf("  %s: %d rows, %d changed\n", src.Slug, len(rows), ct.RowsAffected())
	return nil
}
