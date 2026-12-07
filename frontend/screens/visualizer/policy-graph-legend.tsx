import Image from "next/image";
import branchIcon from "@/assets/branch.png";
import fileIcon from "@/assets/file.png";
import roleIcon from "@/assets/Users.png";
import principalIcon from "@/assets/user.png";
import { defaultPolicyGraphVariant } from "@/screens/visualizer/policy-graph.constants";
import { shouldShowApprovalCounts } from "@/screens/visualizer/policy-graph-settings";
import { getPolicyGraphNodePresence } from "@/screens/visualizer/policy-graph.utils";
import type { PolicyGraphSettings } from "@/screens/visualizer/policy-graph-settings";
import type { PolicyGraphCanvasVariant } from "@/screens/visualizer/policy-graph.types";

export function PolicyGraphLegend({
  settings,
  comparison = [defaultPolicyGraphVariant],
}: {
  settings: PolicyGraphSettings;
  comparison?: readonly PolicyGraphCanvasVariant[];
}) {
  const { visibility } = settings;
  const { hasLanes, hasPrincipals, hasApprovals } = getPolicyGraphNodePresence(comparison);
  if (!hasLanes) return null;
  const entries = [
    { label: "Branch", icon: branchIcon, visible: true },
    { label: "File rule", icon: fileIcon, visible: visibility.file },
    { label: "Role", icon: roleIcon, visible: visibility.role },
    { label: "Principal", icon: principalIcon, visible: hasPrincipals && visibility.principal },
    { label: "Approval threshold", visible: hasApprovals && shouldShowApprovalCounts(settings) },
  ];

  return (
    <aside
      aria-label="Graph legend"
      className="pointer-events-none absolute bottom-6 left-6 z-30 flex gap-4 border border-(--dark-gray) bg-white px-4 py-3 text-sm text-black"
    >
      <ul className="space-y-1">
        {entries.filter(({ visible }) => visible).map(({ label, icon }) => (
          <li key={label} className="flex items-center gap-2">
            {icon && <Image src={icon} alt="" className="size-4 object-contain grayscale" />}
            {label}
          </li>
        ))}
      </ul>
    </aside>
  );
}
