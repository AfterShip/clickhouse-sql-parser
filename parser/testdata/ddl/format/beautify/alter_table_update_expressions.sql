-- Origin SQL:
ALTER TABLE t UPDATE a = b > 0 OR c IS NULL, d = e IN (1, 2) IN PARTITION ID '202601' WHERE 1;


-- Beautify SQL:
ALTER TABLE t
UPDATE
  a = b > 0
  OR
    c IS NULL,
  d = e IN (1, 2)
IN PARTITION ID '202601'
WHERE 1;
