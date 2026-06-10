export type TicketPriority = "low" | "medium" | "high";
export type TicketStatus = "open" | "in_progress" | "resolved" | "closed";
export type AssignmentMode = "auto" | "manual";

export type Responsible = {
  id: number;
  name: string;
  active: boolean;
  created_at: string;
};

export type ResponsiblePayload = {
  name: string;
};

export type Ticket = {
  id: number;
  title: string;
  description: string;
  priority: TicketPriority;
  status: TicketStatus;
  responsible_id: number;
  created_at: string;
  updated_at: string;
};

export type TicketStats = {
  total: number;
  open: number;
  in_progress: number;
  resolved: number;
  high_priority: number;
};

export type TicketFilters = {
  status?: TicketStatus | "";
  priority?: TicketPriority | "";
  responsible_id?: string;
  search?: string;
};

export type TicketPayload = {
  title: string;
  description: string;
  priority: TicketPriority;
  status: TicketStatus;
  assignment_mode: AssignmentMode;
  responsible_id: number | null;
};
