"use client";

import type { Dispatch, SetStateAction } from "react";
import type { PolicyGraphSettings } from "@/screens/visualizer/policy-graph-settings";
import {
  CheckboxRow,
  DetailActionButton,
  PanelSection,
  SectionBulletLabel,
  SectionDivider,
  SegmentedControl,
  ToggleRow,
} from "@/components/visualizer/detail/workspace-detail-primitives";

const nodeTypes = [
  ["file", "File rules"],
  ["role", "Roles"],
  ["principal", "Principals"],
  ["threshold", "Thresholds"],
] as const;

const labelOptions = [
  ["showApprovalCounts", "Show approval counts"],
  ["showNodeLegend", "Show node legend"],
] as const;

interface DetailPanelSettingsProps {
  settings: PolicyGraphSettings;
  setSettings: Dispatch<SetStateAction<PolicyGraphSettings>>;
  resetSettings: () => void;
  searchQuery?: string;
}

export function DetailPanelSettings({
  settings,
  setSettings,
  resetSettings,
  searchQuery,
}: DetailPanelSettingsProps) {
  return (
    <div className="space-y-2 px-5 pb-8">
      <PanelSection label="Graph details" searchQuery={searchQuery}>
        <div className="space-y-2 pl-4">
          <SegmentedControl
            options={[{ value: "simple", label: "Simple" }, { value: "detailed", label: "Detailed" }]}
            selected="simple"
          />
          <p className="text-xs text-(--dark-gray)">Graph detail modes are pending definition.</p>
          <SegmentedControl
            options={[
              { value: "vertical", label: "Top to Bottom" },
              { value: "horizontal", label: "Left to Right" },
            ]}
            selected={settings.direction}
            onChange={(value) =>
              setSettings((current) => ({
                ...current,
                direction: value,
              }))
            }
          />
        </div>
      </PanelSection>

      <section className="space-y-4 py-4">
        <SectionBulletLabel
          label="Visible node types"
          searchQuery={searchQuery}
        />
        <div className="space-y-2">
          {nodeTypes.map(([id, label]) => (
            <CheckboxRow
              key={id}
              label={label}
              checked={settings.visibility[id]}
              searchQuery={searchQuery}
              onToggle={() => setSettings((current) => ({
                ...current,
                visibility: { ...current.visibility, [id]: !current.visibility[id] },
              }))}
            />
          ))}
          <CheckboxRow label="Signatures" checked={false} searchQuery={searchQuery} />
          <CheckboxRow label="Expiration" checked={false} searchQuery={searchQuery} />
          <p className="pl-4 text-xs text-(--dark-gray)">Signatures and expiration are unavailable in graph data.</p>
        </div>
        <SectionDivider />
      </section>

      <section className="space-y-4 py-4">
        <SectionBulletLabel label="Labels" searchQuery={searchQuery} />
        <div className="space-y-3">
          {labelOptions.map(([id, label]) => (
            <ToggleRow
              key={id}
              label={label}
              enabled={settings[id]}
              searchQuery={searchQuery}
              onToggle={() => setSettings((current) => ({ ...current, [id]: !current[id] }))}
            />
          ))}
        </div>
        <SectionDivider />
      </section>

      <section className="space-y-4 py-4">
        <SectionBulletLabel label="Data" searchQuery={searchQuery} />
        <div className="space-y-3">
          <ToggleRow label="Use latest policy by default" enabled searchQuery={searchQuery} />
          <ToggleRow label="Show raw metadata warnings" enabled={false} searchQuery={searchQuery} />
          <p className="pl-4 text-xs text-(--dark-gray)">Data preferences are unavailable in this workspace.</p>
        </div>
      </section>

      <div className="pl-4 pt-4">
        <DetailActionButton
          label="Reset to default"
          onClick={resetSettings}
        />
      </div>
    </div>
  );
}
