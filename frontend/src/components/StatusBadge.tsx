import type { TicketPriority, TicketStatus } from "../types/api";
import { priorityLabels, statusLabels } from "../utils/labels";

type StatusBadgeProps =
  | {
      type: "status";
      value: TicketStatus;
    }
  | {
      type: "priority";
      value: TicketPriority;
    };

export function StatusBadge(props: StatusBadgeProps) {
  const label = props.type === "status" ? statusLabels[props.value] : priorityLabels[props.value];

  return <span className={`badge badge-${props.value}`}>{label}</span>;
}
