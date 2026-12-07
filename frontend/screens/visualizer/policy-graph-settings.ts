export interface PolicyGraphSettings {
  visibility: {
    file: boolean;
    role: boolean;
    principal: boolean;
    threshold: boolean;
  };
  direction: "vertical" | "horizontal";
  showApprovalCounts: boolean;
  showNodeLegend: boolean;
}

export function shouldShowApprovalCounts({ visibility, showApprovalCounts }: PolicyGraphSettings) {
  return visibility.role && visibility.threshold && showApprovalCounts;
}
