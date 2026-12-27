CREATE DICTIONARY test.local_dict (id UInt64, name String)
PRIMARY KEY id
SOURCE(CLICKHOUSE(HOST hostName() PORT tcpPort() USER 'default' DB currentDatabase() TABLE concat('my_', 'table')))
LAYOUT(FLAT())
LIFETIME(0);
