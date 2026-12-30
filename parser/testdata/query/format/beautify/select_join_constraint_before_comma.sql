-- Origin SQL:
SELECT * FROM a JOIN b ON a.x = b.x, c;
SELECT * FROM a JOIN b USING (x), c;
SELECT * FROM a JOIN b USING (x, y), c JOIN d USING (z);
SELECT * FROM a JOIN b USING x, y;


-- Beautify SQL:
SELECT
  *
FROM
  a
  JOIN
    b ON a.x = b.x,c;
SELECT
  *
FROM
  a
  JOIN
    b USING (x),c;
SELECT
  *
FROM
  a
  JOIN
    b USING (x, y),c
  JOIN
    d USING z;
SELECT
  *
FROM
  a
  JOIN
    b USING x, y;
