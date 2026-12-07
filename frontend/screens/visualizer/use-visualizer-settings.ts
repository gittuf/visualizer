"use client";

import { useState } from "react";
import { demoVisualizerData } from "@/lib/demo-visualizer-fixture";
import type { DemoVisualizerData } from "@/lib/demo-visualizer.types";

export function useVisualizerSettings(
  workspaceData?: DemoVisualizerData | null,
) {
  const defaultSettings =
    workspaceData?.workspaceDetails.settings ??
    demoVisualizerData.workspaceDetails.settings;

  const [settings, setSettings] =
    useState(defaultSettings);

  const resetSettings = () => {
    setSettings(defaultSettings);
  };

  return {
    settings,
    setSettings,
    resetSettings,
  };
}
