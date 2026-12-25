-- Origin SQL:
SELECT (1,), (1), ((a,),), (1, 2,), (a,).1, (*,) FROM t WHERE a IN (1,) ORDER BY (a,);


-- Format SQL:
SELECT (1,), (1), ((a,),), (1, 2), (a,).1, (*,) FROM t WHERE a IN (1,) ORDER BY (a,);
