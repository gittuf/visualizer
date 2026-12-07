"use client";

import { useState } from "react";
import type { PolicyGraphSettings } from "@/screens/visualizer/policy-graph-settings";
import { compareStatusColors } from "@/screens/visualizer/policy-graph.utils";
import { PolicyGraphCanvas } from "@/screens/visualizer/policy-graph-canvas";
import type { PolicyGraphCanvasVariant } from "@/screens/visualizer/policy-graph.types";

interface WorkspaceCompareCanvasProps {
  settings: PolicyGraphSettings;
  baseVersionLabel: string;
  compareVersionLabel: string;
  baseGraph?: PolicyGraphCanvasVariant;
  compareGraph?: PolicyGraphCanvasVariant;
  zoom: number;
  searchQuery?: string;
}

export function WorkspaceCompareCanvas({
  settings,
  baseVersionLabel,
  compareVersionLabel,
  baseGraph,
  compareGraph,
  zoom,
  searchQuery,
}: WorkspaceCompareCanvasProps) {
  const [baseOffset, setBaseOffset] = useState({ x: 0, y: 0 });
  const [compareOffset, setCompareOffset] = useState({ x: 0, y: 0 });

  return (
    <div className="relative flex h-full flex-col bg-[linear-gradient(to_right,rgba(4,8,14,0.06)_1px,transparent_1px),linear-gradient(to_bottom,rgba(4,8,14,0.06)_1px,transparent_1px)] bg-[size:24px_24px]">
      <aside aria-label="Comparison status" className="border-b border-(--dark-gray) bg-white px-4 py-2 text-sm text-black">
        <ul className="flex flex-wrap gap-x-4 gap-y-1">
          {Object.entries(compareStatusColors).map(([status, color]) => (
            <li key={status} className="flex items-center gap-2 capitalize">
              <span aria-hidden="true" className="size-3 rounded-full" style={{ backgroundColor: color }} />
              {status}
            </li>
          ))}
        </ul>
      </aside>
      {baseGraph && compareGraph ? (
        <div className="min-h-0 w-full flex-1 overflow-auto">
          <div className="flex min-h-full min-w-full w-max items-start gap-2 overflow-visible p-4">
            <PolicyGraphCanvas
              graphId="compare-base"
              settings={settings}
              zoom={zoom}
              viewportWidth={980}
              viewportHeight={980}
              offset={baseOffset}
              onOffsetChange={setBaseOffset}
              allowOverflowDrag
              showComparisonStatus
              variant={{
                ...baseGraph,
                repositoryLabel: `Base version: ${baseVersionLabel}`,
              }}
              searchQuery={searchQuery}
            />
            <PolicyGraphCanvas
              graphId="compare-target"
              settings={settings}
              zoom={zoom}
              viewportWidth={980}
              viewportHeight={980}
              offset={compareOffset}
              onOffsetChange={setCompareOffset}
              allowOverflowDrag
              showComparisonStatus
              variant={{
                ...compareGraph,
                repositoryLabel: `Compare version: ${compareVersionLabel}`,
              }}
              searchQuery={searchQuery}
            />
          </div>
        </div>
      ) : (
        <p role="status" className="p-4 text-sm text-(--dark-gray)">
          Policy data for one or both selected versions is unavailable.
        </p>
      )}
    </div>
  );
}
