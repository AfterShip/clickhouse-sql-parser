-- Origin SQL:
SELECT quantile(0.5)(DISTINCT x), groupArraySample(5, 1)(DISTINCT y) FROM t;


-- Beautify SQL:
SELECT
  quantile(0.5)(DISTINCT x),
  groupArraySample(5, 1)(DISTINCT y)
FROM
  t;
