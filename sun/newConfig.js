// config.js
const env = process.env.NODE_ENV || "development";

const base = {
  env,
  app: {
    name: "dummy-app",
    version: "1.0.0",
  },
  server: {
    host: process.env.HOST || "localhost",
    port: Number(process.env.PORT) || 3000,
  },
  db: {
    host: process.env.DB_HOST || "localhost",
    port: Number(process.env.DB_PORT) || 5432,
    name: process.env.DB_NAME || "dummy_db",
    user: process.env.DB_USER || "admin",
    password: process.env.DB_PASSWORD || "password",
  },
  jwt: {
    secret: process.env.JWT_SECRET || "dummy-secret",
    expiresIn: "1h",
  },
  logging: {
    level: process.env.LOG_LEVEL || "info",
  },
  features: {
    enableSignup: true,
    enableEmails: false,
  },
};

const overrides = {
  development: {
    logging: { level: "debug" },
  },
  test: {
    db: { name: "dummy_db_test" },
    logging: { level: "silent" },
  },
  production: {
    server: { host: "0.0.0.0" },
    logging: { level: "warn" },
    features: { enableEmails: true },
  },
};

// Shallow-merge each top-level section
const envConfig = overrides[env] || {};
const config = { ...base };
for (const key of Object.keys(envConfig)) {
  config[key] = { ...base[key], ...envConfig[key] };
}

module.exports = Object.freeze(config);
