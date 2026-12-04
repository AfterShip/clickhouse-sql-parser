-- Origin SQL:
SELECT 1 AS "a\"b", 2 AS `a\`b`, 3 AS "c""d", 4 AS `c``d`;
SELECT 1 AS "x\", 2 AS y, 3 AS z -- ";


-- Beautify SQL:
SELECT
  1 AS "a\"b",
  2 AS `a\`b`,
  3 AS "c""d",
  4 AS `c``d`;
SELECT
  1 AS "x\", 2 AS y, 3 AS z -- ";
