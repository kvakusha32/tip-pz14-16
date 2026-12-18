SELECT left(query,100) AS query,calls,round(total_exec_time::numeric,2) AS total_ms,round(mean_exec_time::numeric,3) AS mean_ms,rows FROM pg_stat_statements ORDER BY total_exec_time DESC LIMIT 10;
