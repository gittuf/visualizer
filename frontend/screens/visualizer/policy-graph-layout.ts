import {
  boundary,
  branchBox,
  fileBox,
  layoutHeight,
  layoutWidth,
  principalBox,
  roleBox,
  rowY,
} from "./policy-graph.constants";
import type { PolicyGraphSettings } from "./policy-graph-settings";
import type { PolicyGraphChangeStatus, PolicyGraphEdge } from "./policy-graph.types";
import {
  getLaneCenters,
  getLaneNodeChangeTypes,
  getPrincipalChangeType,
  getPrincipalOffsets,
  type resolvePolicyGraphLanes,
} from "./policy-graph.utils";

export interface GraphNodeBox {
  left: number;
  top: number;
  width: number;
  minHeight: number;
}

function nodeBox(center: number, top: number, box: { width: number; height: number }): GraphNodeBox {
  return { left: center - box.width / 2, top, width: box.width, minHeight: box.height };
}

export function buildPolicyGraphLayout(
  lanes: ReturnType<typeof resolvePolicyGraphLanes>,
  settings: PolicyGraphSettings,
) {
  const { visibility, direction } = settings;
  const horizontal = direction === "horizontal";
  const principalOffsets = lanes.map(({ principals }) => getPrincipalOffsets(principals.length));
  const vertical = getLaneCenters(principalOffsets);
  const edges: PolicyGraphEdge[] = [];
  let nextLaneTop = boundary.y + 36;

  function addEdge(
    source: GraphNodeBox,
    target: GraphNodeBox,
    changeType: PolicyGraphChangeStatus,
  ) {
    const startX = horizontal ? source.left + source.width : source.left + source.width / 2;
    const startY = horizontal ? source.top + 26 : source.top + source.minHeight;
    const endX = horizontal ? target.left - 12 : target.left + target.width / 2;
    const endY = horizontal ? target.top + 26 : target.top - 18;
    edges.push({
      d: `M ${startX} ${startY} L ${endX} ${endY}`,
      changeType,
    });
  }

  const laneLayouts = lanes.map((lane, index) => {
    const { principals } = lane;
    // Reserve enough vertical space for the entire principal list, even when hidden.
    const principalStep = principalBox.height;
    const laneHeight = Math.max(roleBox.height, principals.length * principalStep);
    const laneCenter = nextLaneTop + laneHeight / 2;
    const center = vertical.centers[index];
    const branch = horizontal
      ? nodeBox(170, laneCenter - 26, branchBox)
      : nodeBox(center, rowY.branch, branchBox);
    const file = horizontal
      ? nodeBox(450, laneCenter - 26, fileBox)
      : nodeBox(center, rowY.file, fileBox);
    const role = horizontal
      ? nodeBox(730, laneCenter - 26, roleBox)
      : nodeBox(center, rowY.role, roleBox);
    const offsets = principalOffsets[index];
    const principalLayouts = principals.map((principal, principalIndex) => ({
      principal,
      box: horizontal
        ? nodeBox(1020, laneCenter - 26 + (principalIndex - (principals.length - 1) / 2) * principalStep, principalBox)
        : nodeBox(center + offsets[principalIndex], rowY.principals, principalBox),
    }));
    nextLaneTop += laneHeight + 44;

    const changes = getLaneNodeChangeTypes(lane);
    if (visibility.file) addEdge(branch, file, changes.path);
    if (visibility.file && visibility.role) addEdge(file, role, changes.role);
    if (visibility.role && visibility.principal) {
      principalLayouts.forEach(({ principal, box }) => {
        addEdge(role, box, getPrincipalChangeType(principal, lane));
      });
    }

    return { lane, branch, file, role, principals: principalLayouts };
  });

  const horizontalBoundary = {
    x: 60,
    y: boundary.y,
    width: 1060,
    height: Math.max(240, nextLaneTop - boundary.y + 36),
  };

  return {
    width: horizontal ? 1180 : layoutWidth + vertical.width - boundary.width,
    height: horizontal ? horizontalBoundary.y + horizontalBoundary.height + 60 : layoutHeight,
    boundary: horizontal ? horizontalBoundary : { ...boundary, width: vertical.width },
    lanes: laneLayouts,
    edges,
  };
}

export type PolicyGraphLaneLayout = ReturnType<typeof buildPolicyGraphLayout>["lanes"][number];
