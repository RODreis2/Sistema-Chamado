import { useMemo, useState } from "react";
import { Link } from "react-router-dom";
import { useQuery } from "@tanstack/react-query";
import { Edit, Eye, Filter, Plus, Search, UsersRound } from "lucide-react";
import { getTicketStats, listResponsibles, listTickets } from "../services/api";
import type { TicketFilters } from "../types/api";
import { StatusBadge } from "../components/StatusBadge";
import { formatDate } from "../utils/labels";

const initialFilters: TicketFilters = {
  status: "",
  priority: "",
  responsible_id: "",
  search: ""
};

export function TicketListPage() {
  const [filters, setFilters] = useState<TicketFilters>(initialFilters);
  const [draftFilters, setDraftFilters] = useState<TicketFilters>(initialFilters);

  const responsiblesQuery = useQuery({
    queryKey: ["responsibles"],
    queryFn: listResponsibles
  });

  const ticketsQuery = useQuery({
    queryKey: ["tickets", filters],
    queryFn: () => listTickets(filters)
  });

  const statsQuery = useQuery({
    queryKey: ["tickets", "stats"],
    queryFn: getTicketStats
  });

  const responsibleByID = useMemo(() => {
    return new Map((responsiblesQuery.data ?? []).map((responsible) => [responsible.id, responsible.name]));
  }, [responsiblesQuery.data]);

  function updateDraft(name: keyof TicketFilters, value: string) {
    setDraftFilters((current) => ({ ...current, [name]: value }));
  }

  function submitFilters(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setFilters(draftFilters);
  }

  function clearFilters() {
    setDraftFilters(initialFilters);
    setFilters(initialFilters);
  }

  return (
    <section className="page-stack">
      <div className="page-title-row">
        <div>
          <h2>Chamados</h2>
          <p>Acompanhe demandas abertas, prioridades e responsaveis.</p>
        </div>
        <div className="page-actions">
          <Link className="button button-ghost" to="/responsibles">
            <UsersRound size={18} />
            Responsaveis
          </Link>
          <Link className="button button-primary" to="/tickets/new">
            <Plus size={18} />
            Novo chamado
          </Link>
        </div>
      </div>

      <div className="stats-grid">
        <div className="stat-card">
          <span>Total</span>
          <strong>{statsQuery.data?.total ?? 0}</strong>
        </div>
        <div className="stat-card">
          <span>Abertos</span>
          <strong>{statsQuery.data?.open ?? 0}</strong>
        </div>
        <div className="stat-card">
          <span>Em andamento</span>
          <strong>{statsQuery.data?.in_progress ?? 0}</strong>
        </div>
        <div className="stat-card">
          <span>Resolvidos</span>
          <strong>{statsQuery.data?.resolved ?? 0}</strong>
        </div>
        <div className="stat-card stat-card-alert">
          <span>Alta prioridade</span>
          <strong>{statsQuery.data?.high_priority ?? 0}</strong>
        </div>
      </div>

      <form className="toolbar" onSubmit={submitFilters}>
        <div className="search-field">
          <Search size={18} />
          <input
            value={draftFilters.search}
            onChange={(event) => updateDraft("search", event.target.value)}
            placeholder="Buscar por titulo ou descricao"
          />
        </div>

        <select value={draftFilters.status} onChange={(event) => updateDraft("status", event.target.value)}>
          <option value="">Todos os status</option>
          <option value="open">Aberto</option>
          <option value="in_progress">Em andamento</option>
          <option value="resolved">Resolvido</option>
          <option value="closed">Fechado</option>
        </select>

        <select value={draftFilters.priority} onChange={(event) => updateDraft("priority", event.target.value)}>
          <option value="">Todas as prioridades</option>
          <option value="low">Baixa</option>
          <option value="medium">Media</option>
          <option value="high">Alta</option>
        </select>

        <select
          value={draftFilters.responsible_id}
          onChange={(event) => updateDraft("responsible_id", event.target.value)}
        >
          <option value="">Todos os responsaveis</option>
          {(responsiblesQuery.data ?? []).map((responsible) => (
            <option key={responsible.id} value={responsible.id}>
              {responsible.name}
            </option>
          ))}
        </select>

        <button className="button button-secondary" type="submit">
          <Filter size={17} />
          Filtrar
        </button>
        <button className="button button-ghost" type="button" onClick={clearFilters}>
          Limpar
        </button>
      </form>

      <div className="table-panel">
        {ticketsQuery.isLoading ? <div className="empty-state">Carregando chamados...</div> : null}
        {ticketsQuery.isError ? <div className="error-state">{ticketsQuery.error.message}</div> : null}
        {!ticketsQuery.isLoading && !ticketsQuery.isError && (ticketsQuery.data?.length ?? 0) === 0 ? (
          <div className="empty-state">Nenhum chamado encontrado.</div>
        ) : null}

        {!ticketsQuery.isLoading && !ticketsQuery.isError && (ticketsQuery.data?.length ?? 0) > 0 ? (
          <div className="table-scroll">
            <table>
              <thead>
                <tr>
                  <th>Titulo</th>
                  <th>Status</th>
                  <th>Prioridade</th>
                  <th>Responsavel</th>
                  <th>Atualizado em</th>
                  <th aria-label="Acoes" />
                </tr>
              </thead>
              <tbody>
                {ticketsQuery.data?.map((ticket) => (
                  <tr key={ticket.id}>
                    <td>
                      <strong>{ticket.title}</strong>
                      <span>{ticket.description}</span>
                    </td>
                    <td>
                      <StatusBadge type="status" value={ticket.status} />
                    </td>
                    <td>
                      <StatusBadge type="priority" value={ticket.priority} />
                    </td>
                    <td>{responsibleByID.get(ticket.responsible_id) ?? `#${ticket.responsible_id}`}</td>
                    <td>{formatDate(ticket.updated_at)}</td>
                    <td className="action-cell">
                      <Link className="icon-button" to={`/tickets/${ticket.id}`} aria-label="Ver chamado">
                        <Eye size={17} />
                      </Link>
                      <Link className="icon-button" to={`/tickets/${ticket.id}/edit`} aria-label="Editar chamado">
                        <Edit size={17} />
                      </Link>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        ) : null}
      </div>
    </section>
  );
}
