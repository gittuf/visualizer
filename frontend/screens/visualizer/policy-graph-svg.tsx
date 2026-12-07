"use client";

import {
  compareStatusColors,
  getEdgeColor,
} from "@/screens/visualizer/policy-graph.utils";
import type { PolicyGraphEdge } from "@/screens/visualizer/policy-graph.types";

interface PolicyGraphSvgProps {
  boundaryFill: string;
  boundary: { x: number; y: number; width: number; height: number };
  width: number;
  height: number;
  graphId: string;
  isDraggingBoundary: boolean;
  paths: PolicyGraphEdge[];
}

export function PolicyGraphSvg({
  boundaryFill,
  boundary,
  width,
  height,
  graphId,
  isDraggingBoundary,
  paths,
}: PolicyGraphSvgProps) {
  return (
    <svg
      aria-hidden="true"
      className="pointer-events-none absolute inset-0 h-full w-full"
      viewBox={`0 0 ${width} ${height}`}
      preserveAspectRatio="xMidYMin meet"
    >
      <defs>
        {Object.entries(compareStatusColors).map(([status, color]) => (
          <marker
            key={status}
            id={`policy-arrow-${graphId}-${status}`}
            markerWidth="10"
            markerHeight="10"
            refX="8"
            refY="5"
            orient="auto"
          >
            <path
              d="M1,1 L8,5 L1,9"
              fill="none"
              stroke={color}
              strokeWidth="1.5"
              strokeLinecap="round"
            />
          </marker>
        ))}
      </defs>

      <rect
        x={boundary.x}
        y={boundary.y}
        width={boundary.width}
        height={boundary.height}
        fill={boundaryFill}
        stroke={isDraggingBoundary ? "var(--modified-color)" : "var(--dark-gray)"}
        strokeWidth="1.5"
        strokeDasharray="6 6"
      />

      {paths.map((path, index) => (
        <path
          key={index}
          d={path.d}
          stroke={getEdgeColor(path.changeType)}
          strokeWidth="1.5"
          fill="none"
          markerEnd={`url(#policy-arrow-${graphId}-${path.changeType})`}
        />
      ))}
    </svg>
  );
}
