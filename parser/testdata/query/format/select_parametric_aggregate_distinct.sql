-- Origin SQL:
SELECT quantile(0.5)(DISTINCT x), groupArraySample(5, 1)(DISTINCT y) FROM t;


-- Format SQL:
SELECT quantile(0.5)(DISTINCT x), groupArraySample(5, 1)(DISTINCT y) FROM t;
