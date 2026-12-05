const { Pool } = require("pg");
const fs = require("node:fs/promises");
const path = require("node:path");

process.loadEnvFile();

function createPool() {
  return new Pool({
    connectionString: process.env.DATABASE_URL,
    max: 20,
    connectionTimeoutMillis: 5000,
    idleTimeoutMillis: 30000,
  });
}

async function initializeDatabase(pool) {
  const schema = await fs.readFile(path.join(__dirname, "schema.sql"), "utf8");

  await pool.query(schema);
}

module.exports = { createPool, initializeDatabase };
