import type { Responsible, ResponsiblePayload, Ticket, TicketFilters, TicketPayload, TicketStats } from "../types/api";

const API_URL = import.meta.env.VITE_API_URL ?? "";

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(`${API_URL}${path}`, {
    ...init,
    headers: {
      "Content-Type": "application/json",
      ...init?.headers
    }
  });

  if (!response.ok) {
    const data = (await response.json().catch(() => null)) as { error?: string } | null;
    throw new Error(data?.error ?? "Erro ao comunicar com a API");
  }

  if (response.status === 204) {
    return undefined as T;
  }

  return response.json() as Promise<T>;
}

export function listResponsibles() {
  return request<Responsible[]>("/api/responsibles");
}

export function createResponsible(payload: ResponsiblePayload) {
  return request<Responsible>("/api/responsibles", {
    method: "POST",
    body: JSON.stringify(payload)
  });
}

export function listTickets(filters: TicketFilters) {
  const params = new URLSearchParams();

  if (filters.status) params.set("status", filters.status);
  if (filters.priority) params.set("priority", filters.priority);
  if (filters.responsible_id) params.set("responsible_id", filters.responsible_id);
  if (filters.search) params.set("search", filters.search);

  const query = params.toString();
  return request<Ticket[]>(`/api/tickets${query ? `?${query}` : ""}`);
}

export function getTicketStats() {
  return request<TicketStats>("/api/tickets/stats");
}

export function getTicket(id: number) {
  return request<Ticket>(`/api/tickets/${id}`);
}

export function createTicket(payload: TicketPayload) {
  return request<Ticket>("/api/tickets", {
    method: "POST",
    body: JSON.stringify(payload)
  });
}

export function updateTicket(id: number, payload: TicketPayload) {
  return request<Ticket>(`/api/tickets/${id}`, {
    method: "PUT",
    body: JSON.stringify(payload)
  });
}

export function deleteTicket(id: number) {
  return request<void>(`/api/tickets/${id}`, {
    method: "DELETE"
  });
}
