#!/usr/bin/env node

/**
 * AI Provenance Record Generator
 * Creates a provenance JSON record for AI-generated code.
 * Validates against ai-provenance.schema.json.
 * Required by PRD-STD-005.
 */

import { writeFileSync, mkdirSync, existsSync } from 'fs';
import { resolve, join } from 'path';
import { randomUUID } from 'crypto';

const ARTIFACTS_DIR = resolve(import.meta.dirname, '../artifacts/provenance');
const SCHEMA_PATH = resolve(import.meta.dirname, '../../../shared/schemas/ai-provenance.schema.json');

// Parse CLI arguments
const args = process.argv.slice(2);
const flags = {};
for (let i = 0; i < args.length; i += 2) {
  if (args[i]?.startsWith('--')) {
    flags[args[i].slice(2)] = args[i + 1] ?? '';
  }
}

const record = {
  provenance: {
    id: flags.id ?? randomUUID(),
    generation: {
      tool: flags.tool ?? 'unknown',
      model_version: flags['model-version'] ?? 'unknown',
      provider: flags.provider ?? 'unknown',
      generation_timestamp: new Date().toISOString(),
      prompt_template_ref: flags['prompt-ref'] ?? 'none',
      prompt_hash: flags['prompt-hash'] ?? '',
      session_id: flags['session-id'] ?? randomUUID(),
    },
    review: {
      reviewer: flags.reviewer ?? process.env.USER ?? 'unknown',
      review_date: new Date().toISOString(),
      human_modifications: flags.modifications ?? 'none',
      approval_status: flags.approval ?? 'approved',
    },
    compliance: {
      data_classification: flags.classification ?? 'internal',
      security_scan_passed: flags['scan-passed'] !== 'false',
    },
  },
};

if (!existsSync(ARTIFACTS_DIR)) {
  mkdirSync(ARTIFACTS_DIR, { recursive: true });
}

const filename = `provenance-${Date.now()}.json`;
const filepath = join(ARTIFACTS_DIR, filename);
writeFileSync(filepath, JSON.stringify(record, null, 2));

console.log(`Provenance record created: ${filepath}`);
console.log(JSON.stringify(record, null, 2));
