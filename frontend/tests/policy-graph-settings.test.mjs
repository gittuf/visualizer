import assert from "node:assert/strict";
import { existsSync } from "node:fs";
import { registerHooks } from "node:module";
import { test } from "node:test";

// Match the frontend's alias and extensionless imports in Node's test runner.
registerHooks({
  resolve(specifier, context, nextResolve) {
    const url = specifier.startsWith("@/")
      ? new URL(specifier.slice(2), new URL("../", import.meta.url))
      : specifier.startsWith("./") && context.parentURL
        ? new URL(specifier, context.parentURL)
        : null;
    if (url?.protocol === "file:" && existsSync(new URL(url.href + ".ts"))) {
      return nextResolve(url.href + ".ts", context);
    }
    return nextResolve(specifier, context);
  },
});

const { demoVisualizerData } = await import("../lib/demo-visualizer-fixture.ts");
const { defaultLanes, defaultPolicyGraphVariant } = await import(
  "../screens/visualizer/policy-graph.constants.ts"
);
const { buildPolicyGraphLayout } = await import("../screens/visualizer/policy-graph-layout.ts");
const { getPolicyGraphNodePresence, resolvePolicyGraphLanes } = await import(
  "../screens/visualizer/policy-graph.utils.ts"
);
const demoLanes = resolvePolicyGraphLanes();
const { shouldShowApprovalCounts } = await import("../screens/visualizer/policy-graph-settings.ts");

const defaults = demoVisualizerData.workspaceDetails.settings;
const settingsFor = (hiddenTypes = [], overrides = {}) => ({
  ...defaults,
  ...overrides,
  visibility: {
    ...defaults.visibility,
    ...Object.fromEntries(hiddenTypes.map((id) => [id, false])),
  },
});

test("approval text requires a visible role, thresholds, and enabled counts", () => {
  assert.equal(defaults.direction, "vertical");
  assert.equal(defaults.showNodeLegend, false);
  assert.equal(shouldShowApprovalCounts(defaults), true);
  assert.equal(shouldShowApprovalCounts(settingsFor(["role"])), false);
  assert.equal(shouldShowApprovalCounts(settingsFor(["threshold"])), false);
  assert.equal(shouldShowApprovalCounts(settingsFor([], { showApprovalCounts: false })), false);
});

test("visibility removes every incident edge and preserves node positions", () => {
  // Each lane draws branch-to-file, file-to-role, then one edge per principal.
  const cases = [
    [[], [0, 1, 2, 3, 4]],
    [["file"], [2, 3, 4]],
    [["role"], [0]],
    [["principal"], [0, 1]],
    [["threshold"], [0, 1, 2, 3, 4]],
    [["file", "principal"], []],
    [["role", "principal"], [0]],
  ];
  for (const direction of ["vertical", "horizontal"]) {
    const layoutWith = (hidden) =>
      buildPolicyGraphLayout(demoLanes, {
        ...settingsFor(hidden),
        direction,
      });
    const full = layoutWith([]);
    for (const [hidden, remaining] of cases) {
      const filtered = layoutWith(hidden);
      const expected = full.edges.filter((_, index) => remaining.includes(index % 5));
      assert.deepEqual(filtered.edges, expected, hidden.join(", "));
      assert.deepEqual(filtered.lanes, full.lanes);
      assert.deepEqual(filtered.boundary, full.boundary);
    }
  }
});

test("horizontal layout keeps upright node boxes and edges inside the boundary", () => {
  const settings = settingsFor([], { direction: "horizontal" });
  const graph = buildPolicyGraphLayout(demoLanes, settings);
  const { branch, file, role, principals } = graph.lanes[0];
  assert.ok(branch.left < file.left && file.left < role.left);
  assert.equal(branch.top, file.top);
  assert.ok(principals.every(({ box }) => box.left > role.left));
  assert.ok(graph.lanes[1].branch.top > branch.top);
  for (const lane of graph.lanes) {
    for (const box of [lane.branch, lane.file, lane.role, ...lane.principals.map(({ box }) => box)]) {
      assert.ok(box.left >= graph.boundary.x && box.top >= graph.boundary.y);
      assert.ok(box.left + box.width <= graph.boundary.x + graph.boundary.width);
      assert.ok(box.top + box.minHeight <= graph.boundary.y + graph.boundary.height);
    }
  }
});

test("visibility does not create a relationship or assign a change status to another edge", () => {
  const lanes = [{
    ...defaultLanes[0],
    pathStatus: "modified",
    roleStatus: "added",
    principals: [{ name: "Alice", status: "removed" }],
  }];
  const original = structuredClone(lanes);
  const resolved = resolvePolicyGraphLanes({ lanes });
  const statuses = (hidden) =>
    buildPolicyGraphLayout(resolved, settingsFor(hidden)).edges.map(({ changeType }) => changeType);
  assert.deepEqual(statuses([]), ["modified", "added", "removed"]);
  assert.deepEqual(statuses(["file"]), ["removed"]);
  assert.deepEqual(statuses(["role"]), ["modified"]);
  assert.deepEqual(statuses(["principal"]), ["modified", "added"]);
  assert.deepEqual(lanes, original);
});

const { buildComparisonResult } = await import("../screens/visualizer/compare.utils.ts");

test("unavailable revisions yield no diff, while a loaded empty revision can add or remove a lane", () => {
  const loaded = { lanes: [{ ...defaultLanes[0], principals: [{ name: "Alice" }] }] };
  const empty = { lanes: [] };
  assert.equal(buildComparisonResult(undefined, loaded, ""), null);
  assert.equal(buildComparisonResult(loaded, undefined, ""), null);
  assert.equal(buildComparisonResult({}, loaded, ""), null);
  assert.equal(buildComparisonResult(loaded, {}, ""), null);
  assert.equal(buildComparisonResult(empty, loaded, "").compareGraph.lanes[0].status, "added");
  assert.equal(buildComparisonResult(loaded, empty, "").compareGraph.lanes[0].status, "removed");
  assert.deepEqual(buildComparisonResult(empty, empty, "").compareGraph.lanes, []);
});

test("empty graphs retain valid bounds with no nodes or edges in either direction", () => {
  for (const direction of ["vertical", "horizontal"]) {
    const graph = buildPolicyGraphLayout(resolvePolicyGraphLanes({ lanes: [] }), {
      ...settingsFor(),
      direction,
    });
    assert.deepEqual(graph.lanes, []);
    assert.deepEqual(graph.edges, []);
    assert.ok(graph.width > graph.boundary.x + graph.boundary.width);
    assert.ok(graph.height > graph.boundary.y + graph.boundary.height);
  }
});

test("resolved data distinguishes explicit empty lanes, omitted principals, and supplied names", () => {
  const lane = { ...defaultLanes[0], approvals: " " };
  assert.deepEqual(getPolicyGraphNodePresence([{ lanes: [] }]), {
    hasLanes: false, hasPrincipals: false, hasApprovals: false,
  });
  const sparse = { lanes: [lane] };
  assert.deepEqual(getPolicyGraphNodePresence([sparse, { lanes: [] }]), {
    hasLanes: true, hasPrincipals: false, hasApprovals: false,
  });
  const graph = buildPolicyGraphLayout(resolvePolicyGraphLanes(sparse), settingsFor());
  assert.equal(graph.edges.length, 2);
  assert.deepEqual(graph.lanes[0].principals, []);
  assert.deepEqual(resolvePolicyGraphLanes({ ...sparse, principalNames: ["Ada"] })[0].principals, [{ name: "Ada" }]);
  assert.deepEqual(resolvePolicyGraphLanes({
    lanes: [{ ...lane, principals: [] }],
    principalNames: ["Ada"],
  })[0].principals, []);
  assert.deepEqual(getPolicyGraphNodePresence([defaultPolicyGraphVariant]), {
    hasLanes: true, hasPrincipals: true, hasApprovals: true,
  });
});

test("mixed lanes and a large principal list fit without overlapping in either direction", () => {
  const lanes = resolvePolicyGraphLanes({
    lanes: [0, 1, 4, 12, 3].map((count, index) => ({
      ...defaultLanes[0],
      key: String(index),
      principals: Array.from({ length: count }, (_, id) => ({ name: `principal-${id}` })),
    })),
  });
  for (const direction of ["vertical", "horizontal"]) {
    const graph = buildPolicyGraphLayout(lanes, { ...settingsFor(), direction });
    const boxes = graph.lanes.flatMap(({ branch, file, role, principals }) =>
      [branch, file, role, ...principals.map(({ box }) => box)],
    );
    const bounds = graph.boundary;
    assert.equal(graph.edges.length, 30);
    for (const [index, box] of boxes.entries()) {
      const right = box.left + box.width;
      const bottom = box.top + box.minHeight;
      assert.ok(box.left >= bounds.x && right <= bounds.x + bounds.width);
      assert.ok(box.top >= bounds.y && bottom <= bounds.y + bounds.height);
      for (const other of boxes.slice(index + 1)) {
        const overlaps = box.left < other.left + other.width && right > other.left
          && box.top < other.top + other.minHeight && bottom > other.top;
        assert.equal(overlaps, false, `${direction} node overlap: ${JSON.stringify([box, other])}`);
      }
    }
  }
});
