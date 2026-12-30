-- Origin SQL:
CREATE DICTIONARY test.cast_dict (id UInt64)
PRIMARY KEY id
SOURCE(CLICKHOUSE(PORT CAST('9000' AS UInt16) DB substring('xdefault' FROM 2) TABLE format('src_{}', currentDatabase())))
LAYOUT(FLAT())
LIFETIME(0);


-- Beautify SQL:
CREATE DICTIONARY test.cast_dict
(
  id UInt64
)
PRIMARY KEY id
SOURCE(CLICKHOUSE(PORT CAST('9000' AS UInt16) DB substring('xdefault' FROM 2) TABLE format('src_{}', currentDatabase())))
LIFETIME(0)
LAYOUT(FLAT());
