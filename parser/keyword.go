package parser

const (
	KeywordAccess       = "ACCESS"
	KeywordAdd          = "ADD"
	KeywordAdmin        = "ADMIN"
	KeywordAfter        = "AFTER"
	KeywordAlias        = "ALIAS"
	KeywordAll          = "ALL"
	KeywordAlter        = "ALTER"
	KeywordAnd          = "AND"
	KeywordAnti         = "ANTI"
	KeywordAny          = "ANY"
	KeywordAppend       = "APPEND"
	KeywordApply        = "APPLY"
	KeywordArray        = "ARRAY"
	KeywordAs           = "AS"
	KeywordAsc          = "ASC"
	KeywordAscending    = "ASCENDING"
	KeywordAsof         = "ASOF"
	KeywordAssume       = "ASSUME"
	KeywordAst          = "AST"
	KeywordAsync        = "ASYNC"
	KeywordAttach       = "ATTACH"
	KeywordBetween      = "BETWEEN"
	KeywordBoth         = "BOTH"
	KeywordBy           = "BY"
	KeywordCache        = "CACHE"
	KeywordCase         = "CASE"
	KeywordCast         = "CAST"
	KeywordChanged      = "CHANGED"
	KeywordCheck        = "CHECK"
	KeywordClear        = "CLEAR"
	KeywordCluster      = "CLUSTER"
	KeywordClusters     = "CLUSTERS"
	KeywordCodec        = "CODEC"
	KeywordCollate      = "COLLATE"
	KeywordCollection   = "COLLECTION"
	KeywordColumn       = "COLUMN"
	KeywordColumns      = "COLUMNS"
	KeywordComment      = "COMMENT"
	KeywordCompiled     = "COMPILED"
	KeywordCompression  = "COMPRESSION"
	KeywordConfig       = "CONFIG"
	KeywordConstraint   = "CONSTRAINT"
	KeywordCreate       = "CREATE"
	KeywordCross        = "CROSS"
	KeywordCube         = "CUBE"
	KeywordCurrent      = "CURRENT"
	KeywordCurrentUser  = "CURRENT_USER"
	KeywordDatabase     = "DATABASE"
	KeywordDatabases    = "DATABASES"
	KeywordDate         = "DATE"
	KeywordDay          = "DAY"
	KeywordDeduplicate  = "DEDUPLICATE"
	KeywordDefault      = "DEFAULT"
	KeywordDelay        = "DELAY"
	KeywordDelete       = "DELETE"
	KeywordDepends      = "DEPENDS"
	KeywordDesc         = "DESC"
	KeywordDescending   = "DESCENDING"
	KeywordDescribe     = "DESCRIBE"
	KeywordDetach       = "DETACH"
	KeywordDetached     = "DETACHED"
	KeywordDictionaries = "DICTIONARIES"
	KeywordDictionary   = "DICTIONARY"
	KeywordDisk         = "DISK"
	KeywordDistinct     = "DISTINCT"
	KeywordDistributed  = "DISTRIBUTED"
	KeywordDrop         = "DROP"
	KeywordDNS          = "DNS"
	KeywordElse         = "ELSE"
	KeywordEmbedded     = "EMBEDDED"
	KeywordEmpty        = "EMPTY"
	KeywordEnd          = "END"
	KeywordEngine       = "ENGINE"
	KeywordEngines      = "ENGINES"
	KeywordEstimate     = "ESTIMATE"
	KeywordEvents       = "EVENTS"
	KeywordEvery        = "EVERY"
	KeywordExcept       = "EXCEPT"
	KeywordExists       = "EXISTS"
	KeywordExplain      = "EXPLAIN"
	KeywordExpression   = "EXPRESSION"
	KeywordExtended     = "EXTENDED"
	KeywordExtract      = "EXTRACT"
	KeywordFalse        = "FALSE"
	KeywordFetches      = "FETCHES"
	KeywordFields       = "FIELDS"
	KeywordFileSystem   = "FILESYSTEM"
	KeywordFill         = "FILL"
	KeywordFinal        = "FINAL"
	KeywordFirst        = "FIRST"
	KeywordFlush        = "FLUSH"
	KeywordFollowing    = "FOLLOWING"
	KeywordFor          = "FOR"
	KeywordFormat       = "FORMAT"
	KeywordFreeze       = "FREEZE"
	KeywordFrom         = "FROM"
	KeywordFull         = "FULL"
	KeywordFunction     = "FUNCTION"
	KeywordFunctions    = "FUNCTIONS"
	KeywordGlobal       = "GLOBAL"
	KeywordGrant        = "GRANT"
	KeywordGrantees     = "GRANTEES"
	KeywordGranularity  = "GRANULARITY"
	KeywordGroup        = "GROUP"
	KeywordGrouping     = "GROUPING"
	KeywordHaving       = "HAVING"
	KeywordHierarchical = "HIERARCHICAL"
	KeywordHost         = "HOST"
	KeywordHour         = "HOUR"
	KeywordId           = "ID"
	KeywordIdentified   = "IDENTIFIED"
	KeywordIf           = "IF"
	KeywordIlike        = "ILIKE"
	KeywordIn           = "IN"
	KeywordIndex        = "INDEX"
	KeywordIndexes      = "INDEXES"
	KeywordIndices      = "INDICES"
	KeywordInf          = "INF"
	KeywordInjective    = "INJECTIVE"
	KeywordInner        = "INNER"
	KeywordInsert       = "INSERT"
	KeywordIntersect    = "INTERSECT"
	KeywordInterval     = "INTERVAL"
	KeywordInterpolate  = "INTERPOLATE"
	KeywordInto         = "INTO"
	KeywordIp           = "IP"
	KeywordIs           = "IS"
	KeywordIs_object_id = "IS_OBJECT_ID"
	KeywordJoin         = "JOIN"
	KeywordJSON         = "JSON"
	KeywordKey          = "KEY"
	KeywordKeys         = "KEYS"
	KeywordKill         = "KILL"
	KeywordKerberos     = "KERBEROS"
	KeywordLast         = "LAST"
	KeywordLayout       = "LAYOUT"
	KeywordLdap         = "LDAP"
	KeywordLeading      = "LEADING"
	KeywordLeft         = "LEFT"
	KeywordLevel        = "LEVEL"
	KeywordLifetime     = "LIFETIME"
	KeywordLike         = "LIKE"
	KeywordLimit        = "LIMIT"
	KeywordLive         = "LIVE"
	KeywordLocal        = "LOCAL"
	KeywordLogs         = "LOGS"
	KeywordMark         = "MARK"
	KeywordMaterialize  = "MATERIALIZE"
	KeywordMaterialized = "MATERIALIZED"
	KeywordMax          = "MAX"
	KeywordMerges       = "MERGES"
	KeywordMin          = "MIN"
	KeywordMinute       = "MINUTE"
	KeywordModify       = "MODIFY"
	KeywordMonth        = "MONTH"
	KeywordMove         = "MOVE"
	KeywordMoves        = "MOVES"
	KeywordMutation     = "MUTATION"
	KeywordName         = "NAME"
	KeywordNamed        = "NAMED"
	KeywordNan_sql      = "NAN_SQL"
	KeywordNatural      = "NATURAL"
	KeywordNo           = "NO"
	KeywordNone         = "NONE"
	KeywordNot          = "NOT"
	KeywordNull         = "NULL"
	KeywordNulls        = "NULLS"
	KeywordOffset       = "OFFSET"
	KeywordOn           = "ON"
	KeywordOptimize     = "OPTIMIZE"
	KeywordOption       = "OPTION"
	KeywordOr           = "OR"
	KeywordOrder        = "ORDER"
	KeywordOverridable  = "OVERRIDABLE"
	KeywordOuter        = "OUTER"
	KeywordOutfile      = "OUTFILE"
	KeywordOver         = "OVER"
	KeywordOverlay      = "OVERLAY"
	KeywordOverlayUTF8  = "OVERLAYUTF8"
	KeywordPartition    = "PARTITION"
	KeywordPaste        = "PASTE"
	KeywordPermanently  = "PERMANENTLY"
	KeywordPlacing      = "PLACING"
	KeywordPipeline     = "PIPELINE"
	KeywordPlan         = "PLAN"
	KeywordPolicy       = "POLICY"
	KeywordPolicies     = "POLICIES"
	KeywordPermissive   = "PERMISSIVE"
	KeywordPrivileges   = "PRIVILEGES"
	KeywordProcesslist  = "PROCESSLIST"
	KeywordResource     = "RESOURCE"
	KeywordRestrictive  = "RESTRICTIVE"
	KeywordPopulate     = "POPULATE"
	KeywordPreceding    = "PRECEDING"
	KeywordPrewhere     = "PREWHERE"
	KeywordPrimary      = "PRIMARY"
	KeywordProjection   = "PROJECTION"
	KeywordQualify      = "QUALIFY"
	KeywordQuarter      = "QUARTER"
	KeywordQuery        = "QUERY"
	KeywordQueues       = "QUEUES"
	KeywordQuota        = "QUOTA"
	KeywordRandomize    = "RANDOMIZE"
	KeywordRange        = "RANGE"
	KeywordRealm        = "REALM"
	KeywordRecompress   = "RECOMPRESS"
	KeywordRefresh      = "REFRESH"
	KeywordRegexp       = "REGEXP"
	KeywordReload       = "RELOAD"
	KeywordRemove       = "REMOVE"
	KeywordRename       = "RENAME"
	KeywordReplace      = "REPLACE"
	KeywordReset        = "RESET"
	KeywordReplica      = "REPLICA"
	KeywordReplicated   = "REPLICATED"
	KeywordReplication  = "REPLICATION"
	KeywordRestart      = "RESTART"
	KeywordRight        = "RIGHT"
	KeywordRole         = "ROLE"
	KeywordRollup       = "ROLLUP"
	KeywordRow          = "ROW"
	KeywordRows         = "ROWS"
	KeywordSample       = "SAMPLE"
	KeywordSecond       = "SECOND"
	KeywordSelect       = "SELECT"
	KeywordSemi         = "SEMI"
	KeywordSends        = "SENDS"
	KeywordServer       = "SERVER"
	KeywordSet          = "SET"
	KeywordSets         = "SETS"
	KeywordSetting      = "SETTING"
	KeywordSettings     = "SETTINGS"
	KeywordShow         = "SHOW"
	KeywordShutdown     = "SHUTDOWN"
	KeywordSkip         = "SKIP"
	KeywordSource       = "SOURCE"
	KeywordStart        = "START"
	KeywordStaleness    = "STALENESS"
	KeywordStdout       = "STDOUT"
	KeywordStep         = "STEP"
	KeywordStop         = "STOP"
	KeywordSubstring    = "SUBSTRING"
	KeywordSync         = "SYNC"
	KeywordSyntax       = "SYNTAX"
	KeywordSystem       = "SYSTEM"
	KeywordTable        = "TABLE"
	KeywordTables       = "TABLES"
	KeywordTemporary    = "TEMPORARY"
	KeywordTest         = "TEST"
	KeywordThen         = "THEN"
	KeywordTies         = "TIES"
	KeywordTimeout      = "TIMEOUT"
	KeywordTimestamp    = "TIMESTAMP"
	KeywordTo           = "TO"
	KeywordTop          = "TOP"
	KeywordTotals       = "TOTALS"
	KeywordTrailing     = "TRAILING"
	KeywordTransaction  = "TRANSACTION"
	KeywordTree         = "TREE"
	KeywordTrim         = "TRIM"
	KeywordTrue         = "TRUE"
	KeywordTruncate     = "TRUNCATE"
	KeywordTtl          = "TTL"
	KeywordType         = "TYPE"
	KeywordUnbounded    = "UNBOUNDED"
	KeywordUncompressed = "UNCOMPRESSED"
	KeywordUnion        = "UNION"
	KeywordUpdate       = "UPDATE"
	KeywordUse          = "USE"
	KeywordUser         = "USER"
	KeywordUsing        = "USING"
	KeywordUntil        = "UNTIL"
	KeywordUuid         = "UUID"
	KeywordValid        = "VALID"
	KeywordValues       = "VALUES"
	KeywordView         = "VIEW"
	KeywordVolume       = "VOLUME"
	KeywordWatch        = "WATCH"
	KeywordWeek         = "WEEK"
	KeywordWhen         = "WHEN"
	KeywordWhere        = "WHERE"
	KeywordWindow       = "WINDOW"
	KeywordWith         = "WITH"
	KeywordWorkload     = "WORKLOAD"
	KeywordYear         = "YEAR"
	KeywordDefiner      = "DEFINER"
	KeywordSQL          = "SQL"
	KeywordSecurity     = "SECURITY"

	// Interval units beyond the singular keyword: the plural, the ODBC
	// SQL_TSI_* form, and the short abbreviation that ClickHouse accepts for
	// every kind (see intervalUnitCanonical for the accepted set).
	KeywordMilliseconds  = "MILLISECONDS"
	KeywordMicrosecond   = "MICROSECOND"
	KeywordMicroseconds  = "MICROSECONDS"
	KeywordNanosecond    = "NANOSECOND"
	KeywordNanoseconds   = "NANOSECONDS"
	KeywordSeconds       = "SECONDS"
	KeywordMinutes       = "MINUTES"
	KeywordHours         = "HOURS"
	KeywordDays          = "DAYS"
	KeywordWeeks         = "WEEKS"
	KeywordMonths        = "MONTHS"
	KeywordQuarters      = "QUARTERS"
	KeywordYears         = "YEARS"
	KeywordMs            = "MS"
	KeywordSs            = "SS"
	KeywordS             = "S"
	KeywordMi            = "MI"
	KeywordN             = "N"
	KeywordHh            = "HH"
	KeywordH             = "H"
	KeywordDd            = "DD"
	KeywordD             = "D"
	KeywordWk            = "WK"
	KeywordWw            = "WW"
	KeywordMm            = "MM"
	KeywordM             = "M"
	KeywordQq            = "QQ"
	KeywordQ             = "Q"
	KeywordYyyy          = "YYYY"
	KeywordYy            = "YY"
	KeywordSqlTsiSecond  = "SQL_TSI_SECOND"
	KeywordSqlTsiMinute  = "SQL_TSI_MINUTE"
	KeywordSqlTsiHour    = "SQL_TSI_HOUR"
	KeywordSqlTsiDay     = "SQL_TSI_DAY"
	KeywordSqlTsiWeek    = "SQL_TSI_WEEK"
	KeywordSqlTsiMonth   = "SQL_TSI_MONTH"
	KeywordSqlTsiQuarter = "SQL_TSI_QUARTER"
	KeywordSqlTsiYear    = "SQL_TSI_YEAR"
	KeywordSqlTsiMs      = "SQL_TSI_MILLISECOND"
	KeywordSqlTsiUs      = "SQL_TSI_MICROSECOND"
	KeywordSqlTsiNs      = "SQL_TSI_NANOSECOND"
)

// KeywordCurrentUserAlt is ClickHouse's CURRENTUSER spelling of CURRENT_USER.
const KeywordCurrentUserAlt = "CURRENTUSER"

// reservedKeywords are the structural keywords — statement starters, clause
// starters and expression operators — that cannot be used as bare identifiers:
// letting them match identifier positions makes a missing name silently swallow
// the next clause (e.g. `SELECT a FROM WHERE b = 1` parsing FROM as an alias).
// Every other keyword is non-reserved and is accepted anywhere an identifier
// is expected (see Parser.matchTokenKind). Positions where even a reserved
// keyword is provably used as a name — after AS, after a dot in a qualified
// name, or a lookahead-disambiguated select item — use parseAnyKeyword.
//
// Keywords that double as ClickHouse function or engine names (IF, LEFT,
// RIGHT, ANY, MIN, MAX, TRIM, SET, JOIN...) must stay non-reserved. So must
// END: it only ever appears as a CASE terminator, which parseColumnCaseExpr
// expects explicitly, and ClickHouse accepts `end` as a column name.
var reservedKeywords = NewSet(
	KeywordAlter,
	KeywordAnd,
	KeywordAs,
	KeywordBetween,
	KeywordBy,
	KeywordCase,
	KeywordCreate,
	KeywordCross,
	KeywordDescribe,
	KeywordDistinct,
	KeywordDrop,
	KeywordElse,
	KeywordExcept,
	KeywordExplain,
	KeywordFormat,
	KeywordFrom,
	KeywordGrant,
	KeywordGroup,
	KeywordHaving,
	KeywordIlike,
	KeywordIn,
	KeywordInner,
	KeywordInsert,
	KeywordInterval,
	KeywordInto,
	KeywordIs,
	KeywordKill,
	KeywordLike,
	KeywordLimit,
	KeywordNot,
	KeywordOffset,
	KeywordOn,
	KeywordOptimize,
	KeywordOr,
	KeywordOrder,
	KeywordPrewhere,
	KeywordRename,
	KeywordSelect,
	KeywordSettings,
	KeywordShow,
	KeywordThen,
	KeywordTruncate,
	KeywordUnion,
	KeywordUse,
	KeywordUsing,
	KeywordWhen,
	KeywordWhere,
	KeywordWindow,
	KeywordWith,
)

var keywords = NewSet(
	KeywordAccess,
	KeywordAdd,
	KeywordAdmin,
	KeywordAfter,
	KeywordAlias,
	KeywordAll,
	KeywordAlter,
	KeywordAnd,
	KeywordAnti,
	KeywordAny,
	KeywordAppend,
	KeywordApply,
	KeywordArray,
	KeywordAs,
	KeywordAsc,
	KeywordAscending,
	KeywordAsof,
	KeywordAssume,
	KeywordAst,
	KeywordAsync,
	KeywordAttach,
	KeywordBetween,
	KeywordBoth,
	KeywordBy,
	KeywordCache,
	KeywordCase,
	KeywordCast,
	KeywordChanged,
	KeywordCheck,
	KeywordClear,
	KeywordCluster,
	KeywordClusters,
	KeywordCodec,
	KeywordCollate,
	KeywordCollection,
	KeywordColumn,
	KeywordColumns,
	KeywordComment,
	KeywordCompiled,
	KeywordCompression,
	KeywordConfig,
	KeywordConstraint,
	KeywordCreate,
	KeywordCross,
	KeywordCube,
	KeywordCurrent,
	KeywordCurrentUser,
	KeywordCurrentUserAlt,
	KeywordDatabase,
	KeywordDatabases,
	KeywordDate,
	KeywordDay,
	KeywordDeduplicate,
	KeywordDefault,
	KeywordDelay,
	KeywordDelete,
	KeywordDepends,
	KeywordDesc,
	KeywordDescending,
	KeywordDescribe,
	KeywordDetach,
	KeywordDetached,
	KeywordDictionaries,
	KeywordDictionary,
	KeywordDisk,
	KeywordDistinct,
	KeywordDistributed,
	KeywordDrop,
	KeywordDNS,
	KeywordElse,
	KeywordEnd,
	KeywordEngine,
	KeywordEngines,
	KeywordEstimate,
	KeywordEmbedded,
	KeywordEmpty,
	KeywordEvents,
	KeywordEvery,
	KeywordExcept,
	KeywordExists,
	KeywordExplain,
	KeywordExpression,
	KeywordExtended,
	KeywordExtract,
	KeywordFalse,
	KeywordFetches,
	KeywordFields,
	KeywordFileSystem,
	KeywordFill,
	KeywordFinal,
	KeywordFirst,
	KeywordFlush,
	KeywordFollowing,
	KeywordFor,
	KeywordFormat,
	KeywordFreeze,
	KeywordFrom,
	KeywordFull,
	KeywordFunction,
	KeywordFunctions,
	KeywordGlobal,
	KeywordGrant,
	KeywordGrantees,
	KeywordGranularity,
	KeywordGroup,
	KeywordGrouping,
	KeywordHaving,
	KeywordHierarchical,
	KeywordHost,
	KeywordHour,
	KeywordId,
	KeywordIdentified,
	KeywordIf,
	KeywordIlike,
	KeywordIn,
	KeywordIndex,
	KeywordIndexes,
	KeywordIndices,
	KeywordInf,
	KeywordInjective,
	KeywordInner,
	KeywordInsert,
	KeywordIntersect,
	KeywordInterval,
	KeywordInterpolate,
	KeywordInto,
	KeywordIp,
	KeywordIs,
	KeywordIs_object_id,
	KeywordJoin,
	KeywordJSON,
	KeywordKey,
	KeywordKeys,
	KeywordKill,
	KeywordKerberos,
	KeywordLast,
	KeywordLayout,
	KeywordLdap,
	KeywordLeading,
	KeywordLeft,
	KeywordLevel,
	KeywordLifetime,
	KeywordLike,
	KeywordLimit,
	KeywordLive,
	KeywordLocal,
	KeywordLogs,
	KeywordMark,
	KeywordMaterialize,
	KeywordMaterialized,
	KeywordMax,
	KeywordMerges,
	KeywordMin,
	KeywordMinute,
	KeywordModify,
	KeywordMonth,
	KeywordMove,
	KeywordMoves,
	KeywordMutation,
	KeywordName,
	KeywordNamed,
	KeywordNan_sql,
	KeywordNatural,
	KeywordNo,
	KeywordNone,
	KeywordNot,
	KeywordNull,
	KeywordNulls,
	KeywordOffset,
	KeywordOn,
	KeywordOptimize,
	KeywordOption,
	KeywordOr,
	KeywordOrder,
	KeywordOuter,
	KeywordOverridable,
	KeywordOutfile,
	KeywordOver,
	KeywordOverlay,
	KeywordOverlayUTF8,
	KeywordPartition,
	KeywordPaste,
	KeywordPermanently,
	KeywordPipeline,
	KeywordPlacing,
	KeywordPlan,
	KeywordPolicy,
	KeywordPolicies,
	KeywordPermissive,
	KeywordPrivileges,
	KeywordProcesslist,
	KeywordResource,
	KeywordRestrictive,
	KeywordPopulate,
	KeywordPreceding,
	KeywordPrewhere,
	KeywordPrimary,
	KeywordProjection,
	KeywordQualify,
	KeywordQuarter,
	KeywordQuery,
	KeywordQueues,
	KeywordQuota,
	KeywordRandomize,
	KeywordRange,
	KeywordRealm,
	KeywordRecompress,
	KeywordRefresh,
	KeywordRegexp,
	KeywordReload,
	KeywordRemove,
	KeywordRename,
	KeywordReplace,
	KeywordReset,
	KeywordReplica,
	KeywordReplicated,
	KeywordReplication,
	KeywordRestart,
	KeywordRight,
	KeywordRole,
	KeywordRollup,
	KeywordRow,
	KeywordRows,
	KeywordSample,
	KeywordSecond,
	KeywordSelect,
	KeywordSemi,
	KeywordSends,
	KeywordServer,
	KeywordSet,
	KeywordSets,
	KeywordSetting,
	KeywordSettings,
	KeywordShow,
	KeywordShutdown,
	KeywordSkip,
	KeywordSource,
	KeywordStart,
	KeywordStaleness,
	KeywordStdout,
	KeywordStep,
	KeywordStop,
	KeywordSubstring,
	KeywordSync,
	KeywordSyntax,
	KeywordSystem,
	KeywordTable,
	KeywordTables,
	KeywordTemporary,
	KeywordTest,
	KeywordThen,
	KeywordTies,
	KeywordTimeout,
	KeywordTimestamp,
	KeywordTo,
	KeywordTop,
	KeywordTotals,
	KeywordTrailing,
	KeywordTransaction,
	KeywordTree,
	KeywordTrim,
	KeywordTrue,
	KeywordTruncate,
	KeywordTtl,
	KeywordType,
	KeywordUnbounded,
	KeywordUncompressed,
	KeywordUnion,
	KeywordUpdate,
	KeywordUse,
	KeywordUser,
	KeywordUsing,
	KeywordUntil,
	KeywordUuid,
	KeywordValid,
	KeywordValues,
	KeywordView,
	KeywordVolume,
	KeywordWatch,
	KeywordWeek,
	KeywordWhen,
	KeywordWhere,
	KeywordWindow,
	KeywordWith,
	KeywordWorkload,
	KeywordYear,
	KeywordDefiner,
	KeywordSQL,
	KeywordSecurity,
	KeywordMilliseconds,
	KeywordMicrosecond,
	KeywordMicroseconds,
	KeywordNanosecond,
	KeywordNanoseconds,
	KeywordSeconds,
	KeywordMinutes,
	KeywordHours,
	KeywordDays,
	KeywordWeeks,
	KeywordMonths,
	KeywordQuarters,
	KeywordYears,
	KeywordMs,
	KeywordSs,
	KeywordS,
	KeywordMi,
	KeywordN,
	KeywordHh,
	KeywordH,
	KeywordDd,
	KeywordD,
	KeywordWk,
	KeywordWw,
	KeywordMm,
	KeywordM,
	KeywordQq,
	KeywordQ,
	KeywordYyyy,
	KeywordYy,
	KeywordSqlTsiSecond,
	KeywordSqlTsiMinute,
	KeywordSqlTsiHour,
	KeywordSqlTsiDay,
	KeywordSqlTsiWeek,
	KeywordSqlTsiMonth,
	KeywordSqlTsiQuarter,
	KeywordSqlTsiYear,
	KeywordSqlTsiMs,
	KeywordSqlTsiUs,
	KeywordSqlTsiNs,
)
