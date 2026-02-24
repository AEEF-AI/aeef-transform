#!/usr/bin/env node

/**
 * Schema Validation Script
 * Validates JSON files against AEEF schemas.
 * Used in CI pipeline for PRD-STD-005 compliance.
 */

import { readFileSync, existsSync, readdirSync, statSync } from 'fs';
import { join, resolve } from 'path';
import Ajv from 'ajv';
import addFormats from 'ajv-formats';

const SCHEMA_DIR = resolve(import.meta.dirname, '../../../shared/schemas');
const ARTIFACTS_DIR = resolve(import.meta.dirname, '../artifacts');

const ajv = new Ajv({ allErrors: true, strict: false });
addFormats(ajv);

function loadSchemas() {
  const schemas = {};
  if (!existsSync(SCHEMA_DIR)) {
    console.warn(`Schema directory not found: ${SCHEMA_DIR}`);
    return schemas;
  }

  const files = readdirSync(SCHEMA_DIR).filter(f => f.endsWith('.schema.json'));
  for (const file of files) {
    const schema = JSON.parse(readFileSync(join(SCHEMA_DIR, file), 'utf-8'));
    const name = file.replace('.schema.json', '');
    schemas[name] = ajv.compile(schema);
    console.log(`  Loaded schema: ${name}`);
  }
  return schemas;
}

function findJsonFiles(dir) {
  if (!existsSync(dir)) return [];
  const results = [];
  const entries = readdirSync(dir);
  for (const entry of entries) {
    const full = join(dir, entry);
    const stat = statSync(full);
    if (stat.isDirectory()) {
      results.push(...findJsonFiles(full));
    } else if (entry.endsWith('.json') && !entry.endsWith('.schema.json')) {
      results.push(full);
    }
  }
  return results;
}

function validateFile(file, validators) {
  const content = JSON.parse(readFileSync(file, 'utf-8'));
  const errors = [];

  for (const [name, validate] of Object.entries(validators)) {
    if (validate(content)) {
      console.log(`  ✓ ${file} validates against ${name}`);
      return { file, valid: true, schema: name };
    }
  }

  return { file, valid: false, errors: ['Does not match any known schema'] };
}

console.log('AEEF Schema Validation');
console.log('======================\n');

console.log('Loading schemas...');
const validators = loadSchemas();
const schemaCount = Object.keys(validators).length;

if (schemaCount === 0) {
  console.log('No schemas found. Validation skipped.');
  process.exit(0);
}

console.log(`\nLoaded ${schemaCount} schemas.\n`);

console.log('Scanning for artifacts...');
const jsonFiles = findJsonFiles(ARTIFACTS_DIR);

if (jsonFiles.length === 0) {
  console.log('No JSON artifacts found to validate. OK.');
  process.exit(0);
}

let hasErrors = false;
for (const file of jsonFiles) {
  const result = validateFile(file, validators);
  if (!result.valid) {
    console.error(`  ✗ ${file}: ${result.errors.join(', ')}`);
    hasErrors = true;
  }
}

if (hasErrors) {
  console.error('\nSchema validation FAILED.');
  process.exit(1);
} else {
  console.log('\nAll artifacts valid.');
}
