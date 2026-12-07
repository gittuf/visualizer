import {
  DIFF_COLORS,
  boundary,
  defaultPolicyGraphVariant,
  principalBox,
  roleBox,
} from "@/screens/visualizer/policy-graph.constants";
import type {
  PolicyGraphCanvasVariant,
  PolicyGraphChangeStatus,
  PolicyGraphLane,
  PolicyGraphPrincipal,
} from "@/screens/visualizer/policy-graph.types";

export function getChangeType(
  status?: PolicyGraphChangeStatus,
): PolicyGraphChangeStatus {
  return status ?? "unchanged";
}

export function getEdgeColor(changeType: PolicyGraphChangeStatus) {
  return DIFF_COLORS[changeType].edge;
}

export function getTextClassName(changeType: PolicyGraphChangeStatus) {
  return DIFF_COLORS[changeType].text;
}

export function getIconClassName(changeType: PolicyGraphChangeStatus) {
  return DIFF_COLORS[changeType].icon;
}

export function getIconFilter(changeType: PolicyGraphChangeStatus) {
  if (changeType === "unchanged") {
    return "grayscale(1)";
  }

  if (changeType === "modified") {
    return "brightness(0) saturate(100%) invert(51%) sepia(92%) saturate(1736%) hue-rotate(204deg) brightness(98%) contrast(90%)";
  }

  if (changeType === "removed") {
    return "brightness(0) saturate(100%) invert(56%) sepia(90%) saturate(3018%) hue-rotate(331deg) brightness(96%) contrast(94%)";
  }

  return "brightness(0) saturate(100%) invert(62%) sepia(62%) saturate(560%) hue-rotate(83deg) brightness(93%) contrast(91%)";
}

export function getNodeTextStyle(
  value: string,
  normalizedSearchQuery: string,
) {
  return normalizedSearchQuery &&
    value.toLowerCase().includes(normalizedSearchQuery)
    ? {
        backgroundColor: "var(--selected-color)",
        borderRadius: "4px",
      }
    : undefined;
}

export function getLaneNodeChangeTypes(lane: PolicyGraphLane) {
  // Diff colors are applied at the most specific rendered element we can infer.
  // A changed approval count should color the approval value and role icon
  // without implicitly coloring unchanged principals beneath that lane.
  const branch = getChangeType(lane.branchStatus);
  const laneDefault = lane.status;
  const path = getChangeType(lane.pathStatus ?? laneDefault);
  const role = getChangeType(lane.roleStatus);
  const approvals = getChangeType(lane.approvalsStatus ?? laneDefault);
  const roleIcon = getChangeType(
    lane.roleStatus ?? lane.approvalsStatus ?? laneDefault,
  );

  return {
    branch,
    path,
    role,
    approvals,
    roleIcon,
  };
}

export function getPrincipalChangeType(
  principal: PolicyGraphPrincipal,
  lane: PolicyGraphLane,
) {
  return getChangeType(principal.status ?? lane.status);
}

export const compareStatusColors: Record<PolicyGraphChangeStatus, string> = {
  added: DIFF_COLORS.added.edge,
  removed: DIFF_COLORS.removed.edge,
  modified: DIFF_COLORS.modified.edge,
  unchanged: DIFF_COLORS.unchanged.edge,
};

export function resolvePolicyGraphLanes(variant: PolicyGraphCanvasVariant = defaultPolicyGraphVariant) {
  const fallbackPrincipals = (variant.principalNames ?? []).map((name) => ({ name }));
  return variant.lanes.map((lane) => ({ ...lane, principals: lane.principals ?? fallbackPrincipals }));
}

export function getLaneCenters(principalOffsets: readonly number[][]) {
  const widths = principalOffsets.map((offsets) =>
    Math.max(roleBox.width, 2 * (offsets.at(-1) ?? 0) + principalBox.width),
  );
  const preferredSpacing = (boundary.width - 420) / Math.max(1, widths.length - 1);
  let occupiedWidth = 0;
  const centers = widths.map((width, index) => {
    const center = index === 0
      ? width / 2
      : Math.max(occupiedWidth + width / 2 + 16, occupiedWidth - widths[index - 1] / 2 + preferredSpacing);
    occupiedWidth = center + width / 2;
    return center;
  });
  const width = Math.max(boundary.width, occupiedWidth + 48);
  const start = boundary.x + (width - occupiedWidth) / 2;
  return { centers: centers.map((center) => center + start), width };
}

export function getPrincipalOffsets(principalCount: number) {
  const step = principalCount === 2 ? 120 : principalBox.width;
  return Array.from({ length: principalCount }, (_, index) =>
    (index - (principalCount - 1) / 2) * step,
  );
}

export function getPolicyGraphNodePresence(variants: readonly PolicyGraphCanvasVariant[]) {
  const lanes = variants.flatMap(resolvePolicyGraphLanes);
  return {
    hasLanes: lanes.length > 0,
    hasPrincipals: lanes.some(({ principals }) => principals.length > 0),
    hasApprovals: lanes.some(({ approvals }) => approvals.trim().length > 0),
  };
}
