// Writes presets.json: the Renovate built-in presets deps' Renovate translation reads, taken
// unchanged from a Renovate checkout's lib/config/presets/internal/*.preset.ts and converted to
// JSON. See README.md.
//
// Usage: node --experimental-strip-types extract-presets.mjs <renovate checkout> > presets.json
import { registerHooks } from 'node:module';
import { join } from 'node:path';
import { pathToFileURL } from 'node:url';

const root = process.argv[2];
if (!root) {
  console.error('usage: extract-presets.mjs <renovate checkout>');
  process.exit(2);
}

// group.preset.ts pulls in lib/util/array.ts for the monorepo presets, which imports
// @sindresorhus/is; the two functions it uses are stubbed so no node_modules are needed.
registerHooks({
  resolve(specifier, context, next) {
    if (specifier === '@sindresorhus/is') {
      return {
        shortCircuit: true,
        url: 'data:text/javascript,export const isArray = Array.isArray; export const isNullOrUndefined = (v) => v == null;',
      };
    }
    return next(specifier, context);
  },
});

// The presets deps resolves itself, by Renovate preset name (<group>:<name>). Presets deps
// handles without their definition (group:monorepos, replacements:*, helpers:* but
// pinGitHubActionDigests, ...) are not listed; see resolver.preset in internal/renovate.
const names = {
  abandonments: ['recommended'],
  config: ['best-practices', 'js-app', 'js-lib', 'recommended'],
  default: [
    'approveMajorUpdates', 'assignAndReview', 'assignee', 'automergeAll', 'automergeBranch',
    'automergeDigest', 'automergeDisabled', 'automergeLinters', 'automergeMajor', 'automergeMinor',
    'automergePatch', 'automergePr', 'automergeRequireAllStatusChecks', 'automergeStableNonMajor',
    'automergeTesters', 'automergeTypes', 'combinePatchMinorReleases', 'configMigration',
    'dependencyDashboard', 'dependencyDashboardApproval', 'disableDependencyDashboard',
    'disableDevDependencies', 'disableDigestUpdates', 'disableDomain', 'disableHost',
    'disableMajorUpdates', 'disablePeerDependencies', 'disablePrControls', 'disableRateLimiting',
    'disableRenovate', 'disableVulnerabilityAlerts', 'doNotPinPackage', 'docker', 'enablePreCommit',
    'enableRenovate', 'enableVulnerabilityAlerts', 'enableVulnerabilityAlertsWithAdditionalLabel',
    'enableVulnerabilityAlertsWithLabel', 'followTag', 'gitSignOff', 'githubComToken', 'gomod',
    'group', 'ignoreModulesAndTests', 'ignoreUnstable', 'includeNodeModules', 'label', 'labels',
    'maintainLockFilesDisabled', 'maintainLockFilesMonthly', 'maintainLockFilesWeekly', 'meteor',
    'noUnscheduledUpdates', 'npm', 'pathSemanticCommitType', 'pinAllExceptPeerDependencies',
    'pinDependencies', 'pinDevDependencies', 'pinDigestsDisabled', 'pinOnlyDevDependencies',
    'pinSkipCi', 'pinVersions', 'prConcurrentLimit10', 'prConcurrentLimit20',
    'prConcurrentLimitNone', 'prHourlyLimit1', 'prHourlyLimit2', 'prHourlyLimit4',
    'prHourlyLimitNone', 'prImmediately', 'prNotPending', 'preserveSemverRanges', 'rebaseStalePrs',
    'renovatePrefix', 'respectLatest', 'reviewer', 'semanticCommitScope',
    'semanticCommitScopeDisabled', 'semanticCommitType', 'semanticCommitTypeAll', 'semanticCommits',
    'semanticCommitsDisabled', 'semanticPrefixChore', 'semanticPrefixFix',
    'semanticPrefixFixDepsChoreOthers', 'separateMajorReleases', 'separateMultipleMajorReleases',
    'separateMultipleMinorReleases', 'separatePatchReleases', 'skipArtifactsUpdate',
    'skipStatusChecks', 'timezone', 'updateNotScheduled', 'widenPeerDependencies',
  ],
  docker: ['disable', 'disableMajor', 'enableMajor', 'pinDigests'],
  group: ['all', 'allDigest', 'allNonMajor'],
  helpers: ['pinGitHubActionDigests'],
  schedule: [
    'automergeDaily', 'automergeEarlyMondays', 'automergeMonthly', 'automergeNonOfficeHours',
    'automergeOfficeHours', 'automergeQuarterly', 'automergeWeekdays', 'automergeWeekends',
    'automergeWeekly', 'automergeYearly', 'daily', 'earlyMondays', 'monthly', 'nonOfficeHours',
    'officeHours', 'quarterly', 'weekdays', 'weekends', 'weekly', 'yearly',
  ],
  security: ['minimumReleaseAgeCrate', 'minimumReleaseAgeNpm', 'minimumReleaseAgePypi'],
  workarounds: ['all', 'nodeDockerVersioning', 'typesNodeVersioning'],
};

const out = {};
for (const [group, list] of Object.entries(names)) {
  const file = join(root, 'lib/config/presets/internal', `${group}.preset.ts`);
  const { presets } = await import(pathToFileURL(file).href);
  for (const name of list) {
    if (!presets[name]) {
      console.error(`${group}:${name}: not in ${file}`);
      process.exit(1);
    }
    out[`${group}:${name}`] = presets[name];
  }
}
process.stdout.write(`${JSON.stringify(out, null, 2)}\n`);
