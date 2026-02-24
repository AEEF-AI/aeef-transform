#!/usr/bin/env node

/**
 * KPI Data Collector
 * Gathers key metrics for the AEEF KPI Dashboard.
 * Outputs a JSON payload matching kpi-dashboard.schema.json.
 * Required by Pillar 4: Measurement & Metrics.
 */

import { execSync } from 'child_process';
import { writeFileSync, mkdirSync, existsSync } from 'fs';
import { resolve, join } from 'path';

const ARTIFACTS_DIR = resolve(import.meta.dirname, '../artifacts/kpi');

function exec(cmd) {
  try {
    return execSync(cmd, { encoding: 'utf-8', stdio: ['pipe', 'pipe', 'pipe'] }).trim();
  } catch {
    return null;
  }
}

function getPRCycleTime() {
  // Average time from PR open to merge (last 30 days)
  // Requires gh CLI; returns placeholder if unavailable
  const result = exec('gh pr list --state merged --limit 10 --json createdAt,mergedAt 2>/dev/null');
  if (!result) return 0;

  try {
    const prs = JSON.parse(result);
    if (prs.length === 0) return 0;

    const totalHours = prs.reduce((sum, pr) => {
      const created = new Date(pr.createdAt);
      const merged = new Date(pr.mergedAt);
      return sum + (merged.getTime() - created.getTime()) / (1000 * 60 * 60);
    }, 0);

    return Math.round((totalHours / prs.length) * 10) / 10;
  } catch {
    return 0;
  }
}

function getVulnerabilityCount() {
  const result = exec('npm audit --json 2>/dev/null');
  if (!result) return { critical: 0, incidents: 0 };

  try {
    const audit = JSON.parse(result);
    return {
      critical: audit.metadata?.vulnerabilities?.critical ?? 0,
      incidents: (audit.metadata?.vulnerabilities?.high ?? 0) +
                 (audit.metadata?.vulnerabilities?.critical ?? 0),
    };
  } catch {
    return { critical: 0, incidents: 0 };
  }
}

function getCoverageData() {
  const result = exec('npm run test -- --reporter=json 2>/dev/null');
  // Coverage data would come from coverage report
  return 0;
}

console.log('AEEF KPI Data Collection');
console.log('========================\n');

const vulns = getVulnerabilityCount();
const prCycleTime = getPRCycleTime();

const kpiPayload = {
  snapshot_date: new Date().toISOString().split('T')[0],
  productivity: {
    idea_to_prototype_days: 0,  // Manually tracked
    pr_cycle_time_hours: prCycleTime,
    deployment_frequency_per_week: 0,  // Manually tracked
  },
  risk: {
    ai_related_incidents: vulns.incidents,
    critical_vulnerabilities: vulns.critical,
    ai_defect_escape_rate: 0,  // Manually tracked
  },
  financial: {
    cost_per_feature: 0,  // Manually tracked
    engineering_hours_saved: 0,  // Manually tracked
    estimated_roi: 0,  // Calculated from above
  },
};

if (!existsSync(ARTIFACTS_DIR)) {
  mkdirSync(ARTIFACTS_DIR, { recursive: true });
}

const filename = `kpi-${kpiPayload.snapshot_date}.json`;
const filepath = join(ARTIFACTS_DIR, filename);
writeFileSync(filepath, JSON.stringify(kpiPayload, null, 2));

console.log(`KPI snapshot saved: ${filepath}`);
console.log(JSON.stringify(kpiPayload, null, 2));
