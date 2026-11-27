local env = 'dev'; // dev | prod

{
  app: {
    name: 'myapp',
    env: env,
    addr: ':9000',
    read_timeout_sec: 15,
    write_timeout_sec: 15,
    shutdown_timeout_sec: 10,
  },
  log: {
    level: if env == 'prod' then 'info' else 'debug',
    format: if env == 'prod' then 'json' else 'text',
    // 留空則輸出到 stdout，可填寫檔案路徑（建議搭配 logrotate 管理切割）
    file: '',
  },
  database: {
    driver: 'mysql', // mysql | postgres | sqlite3
    dsn: 'king:12345678@tcp(127.0.0.1:3306)/data?charset=utf8mb4&parseTime=True&loc=Local',
    max_open_conns: 50,
    max_idle_conns: 10,
    conn_max_lifetime_sec: 3600,
    show_sql: env == 'dev',
    auto_sync: true,
  },
  redis: {
    addr: '127.0.0.1:6379',
    username: '',
    password: '789',
    db: 0,
    pool_size: 20,
  },
  session: {
    key_pair: 'change-this-session-secret-in-production',
    cookie_name: 'wordscard_sid',
    path: '/',
    max_age_sec: 86400 * 7,
    http_only: true,
    same_site: 'lax', // lax | strict | none
    secure: env == 'prod',
  },
}