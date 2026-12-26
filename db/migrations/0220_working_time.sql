-- +goose Up
-- Hours worked, employment and productivity, by country and year, as published
-- by Eurostat (national accounts and Labour Force Survey) and by the OECD.
-- One long table: each series keeps its own unit and definition, described in
-- internal/macro/working_time.go. None of these series is expressed in
-- full-time equivalents.
CREATE TABLE core.working_time (
  series     text NOT NULL,
  geo_code   text NOT NULL,
  geo_label  text NOT NULL,
  year       smallint NOT NULL,
  value      numeric NOT NULL,
  flag       text NOT NULL DEFAULT '',
  source_id  bigint NOT NULL REFERENCES raw.source(id),
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (series, geo_code, year)
);

COMMENT ON TABLE core.working_time IS
  'Hours worked, employment, population, hourly productivity and observed weekly '
  'hours by country and year (Eurostat, OECD). geo_code is the publisher''s own '
  'code: ISO2 and EU27_2020 for Eurostat series, ISO3 for oecd_* series. flag is '
  'the publisher''s observation flag (b = break in series, p = provisional). '
  'Hours per person employed mix full-time, part-time and self-employed: they '
  'describe no individual''s working year.';

-- +goose Down
DROP TABLE core.working_time;
