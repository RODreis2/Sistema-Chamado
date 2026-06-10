import type { TicketPriority, TicketStatus } from "../types/api";

export const priorityLabels: Record<TicketPriority, string> = {
  low: "Baixa",
  medium: "Media",
  high: "Alta"
};

export const statusLabels: Record<TicketStatus, string> = {
  open: "Aberto",
  in_progress: "Em andamento",
  resolved: "Resolvido",
  closed: "Fechado"
};

export function formatDate(value: string) {
  return new Intl.DateTimeFormat("pt-BR", {
    day: "2-digit",
    month: "2-digit",
    year: "numeric",
    hour: "2-digit",
    minute: "2-digit"
  }).format(new Date(value));
}
