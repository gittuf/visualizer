"use client";

import Image from "next/image";
import { compareStatusLabels } from "@/screens/visualizer/policy-graph.constants";
import { shouldShowApprovalCounts } from "@/screens/visualizer/policy-graph-settings";
import type { PolicyGraphChangeStatus } from "@/screens/visualizer/policy-graph.types";
import branchIcon from "@/assets/branch.png";
import fileIcon from "@/assets/file.png";
import usersIcon from "@/assets/Users.png";
import userIcon from "@/assets/user.png";
import {
  getIconClassName,
  getIconFilter,
  getLaneNodeChangeTypes,
  getNodeTextStyle,
  getPrincipalChangeType,
  getTextClassName,
} from "@/screens/visualizer/policy-graph.utils";
import type { PolicyGraphLaneLayout } from "@/screens/visualizer/policy-graph-layout";
import type { PolicyGraphSettings } from "@/screens/visualizer/policy-graph-settings";

interface PolicyGraphLaneColumnProps {
  branchLabel: string;
  layout: PolicyGraphLaneLayout;
  normalizedSearchQuery: string;
  settings: PolicyGraphSettings;
  showComparisonStatus: boolean;
}

export function PolicyGraphLaneColumn({
  branchLabel,
  layout,
  normalizedSearchQuery,
  settings,
  showComparisonStatus,
}: PolicyGraphLaneColumnProps) {
  const { lane, branch, file, role, principals } = layout;
  const { visibility } = settings;
  const changeTypes = getLaneNodeChangeTypes(lane);
  const titleWithStatus = (label: string, status: PolicyGraphChangeStatus) =>
    showComparisonStatus ? `${label} (${compareStatusLabels[status]})` : label;

  return (
    <div>
      <div
        className="absolute flex flex-col items-center text-center"
        style={branch}
      >
        <Image
          src={branchIcon}
          alt=""
          className={`mt-1 h-9 w-9 ${getIconClassName(changeTypes.branch)}`}
          style={{ filter: getIconFilter(changeTypes.branch) }}
          draggable={false}
        />
        <div
          className={`mt-2 line-clamp-2 max-w-full wrap-anywhere text-[16px] leading-[1.3] ${getTextClassName(changeTypes.branch)}`}
          title={titleWithStatus(branchLabel, changeTypes.branch)}
          style={getNodeTextStyle(branchLabel, normalizedSearchQuery)}
        >
          {branchLabel}
          {showComparisonStatus && <span className="sr-only"> ({compareStatusLabels[changeTypes.branch]})</span>}
        </div>
      </div>

      {visibility.file && (
        <div
          className="absolute flex flex-col items-center text-center"
          style={file}
        >
          <Image
            src={fileIcon}
            alt=""
            className={`mt-1 h-12 w-10 ${getIconClassName(changeTypes.path)}`}
            style={{ filter: getIconFilter(changeTypes.path) }}
            draggable={false}
          />
          <div
            className={`mt-2 line-clamp-2 max-w-full wrap-anywhere text-[16px] leading-[1.3] ${getTextClassName(changeTypes.path)}`}
            title={titleWithStatus(lane.pathLabel, changeTypes.path)}
            style={getNodeTextStyle(lane.pathLabel, normalizedSearchQuery)}
          >
            {lane.pathLabel}
            {showComparisonStatus && <span className="sr-only"> ({compareStatusLabels[changeTypes.path]})</span>}
          </div>
        </div>
      )}

      {visibility.role && (
        <div
          className="absolute flex flex-col items-center text-center"
          style={role}
        >
          <Image
            src={usersIcon}
            alt=""
            className={`mt-1 h-12 w-12 ${getIconClassName(changeTypes.roleIcon)}`}
            style={{ filter: getIconFilter(changeTypes.roleIcon) }}
            draggable={false}
          />
          <div
            className={`mt-2 line-clamp-2 max-w-full wrap-anywhere text-[16px] leading-[1.3] ${getTextClassName(changeTypes.roleIcon)}`}
            title={titleWithStatus(lane.roleLabel, changeTypes.roleIcon)}
            style={getNodeTextStyle(lane.roleLabel, normalizedSearchQuery)}
          >
            {lane.roleLabel}
            {showComparisonStatus && <span className="sr-only"> ({compareStatusLabels[changeTypes.roleIcon]})</span>}
          </div>
          {shouldShowApprovalCounts(settings) && lane.approvals.trim() && (
            <div
              className={`mt-1 max-w-full truncate text-[14px] leading-[1.3] ${getTextClassName(changeTypes.approvals)}`}
              title={titleWithStatus(lane.approvals, changeTypes.approvals)}
              style={getNodeTextStyle(lane.approvals, normalizedSearchQuery)}
            >
              {lane.approvals}
              {showComparisonStatus && <span className="sr-only"> ({compareStatusLabels[changeTypes.approvals]})</span>}
            </div>
          )}
        </div>
      )}

      {visibility.principal && principals.map(({ principal, box }) => {
        const principalChangeType = getPrincipalChangeType(principal, lane);

        return (
          <div
            key={`${lane.key}-${principal.name}`}
            className="absolute flex flex-col items-center text-center"
            style={box}
          >
            <Image
              src={userIcon}
              alt=""
              className={`mt-1 h-10 w-auto ${getIconClassName(principalChangeType)}`}
              style={{
                filter: getIconFilter(principalChangeType),
                width: "auto",
              }}
              draggable={false}
            />
            <div
              className={`mt-2 line-clamp-2 max-w-full wrap-anywhere text-[16px] leading-[1.3] ${getTextClassName(principalChangeType)}`}
              title={titleWithStatus(principal.name, principalChangeType)}
              style={getNodeTextStyle(principal.name, normalizedSearchQuery)}
            >
              {principal.name}
              {showComparisonStatus && <span className="sr-only"> ({compareStatusLabels[principalChangeType]})</span>}
            </div>
          </div>
        );
      })}
    </div>
  );
}
