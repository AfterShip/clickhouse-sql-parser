-- Origin SQL:
SELECT 'first line
second line' AS s, concat(x, '
  indented') AS `multi
line` FROM t;


-- Beautify SQL:
SELECT
  'first line
second line' AS s,
  concat(x, '
  indented') AS `multi
line`
FROM
  t;
