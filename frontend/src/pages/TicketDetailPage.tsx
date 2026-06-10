import { Link, useNavigate, useParams } from "react-router-dom";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowLeft, Edit, Trash2 } from "lucide-react";
import { StatusBadge } from "../components/StatusBadge";
import { deleteTicket, getTicket, listResponsibles } from "../services/api";
import { formatDate } from "../utils/labels";

export function TicketDetailPage() {
  const params = useParams();
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const ticketID = Number(params.id);

  const ticketQuery = useQuery({
    queryKey: ["tickets", ticketID],
    queryFn: () => getTicket(ticketID),
    enabled: Number.isFinite(ticketID)
  });

  const responsiblesQuery = useQuery({
    queryKey: ["responsibles"],
    queryFn: listResponsibles
  });

  const deleteMutation = useMutation({
    mutationFn: () => deleteTicket(ticketID),
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ["tickets"] });
      navigate("/");
    }
  });

  const responsible = responsiblesQuery.data?.find((item) => item.id === ticketQuery.data?.responsible_id);

  function handleDelete() {
    if (!window.confirm("Remover este chamado?")) return;
    deleteMutation.mutate();
  }

  return (
    <section className="page-stack">
      <div className="page-title-row">
        <div>
          <h2>Detalhe do chamado</h2>
          <p>Consulte os dados atuais antes de editar ou encerrar o registro.</p>
        </div>
        <Link className="button button-ghost" to="/">
          <ArrowLeft size={18} />
          Voltar
        </Link>
      </div>

      <div className="detail-panel">
        {ticketQuery.isLoading ? <div className="empty-state">Carregando chamado...</div> : null}
        {ticketQuery.isError ? <div className="error-state">{ticketQuery.error.message}</div> : null}
        {deleteMutation.isError ? <div className="error-state">{deleteMutation.error.message}</div> : null}

        {ticketQuery.data ? (
          <>
            <div className="detail-header">
              <div>
                <h3>{ticketQuery.data.title}</h3>
                <p>{ticketQuery.data.description}</p>
              </div>
              <div className="detail-badges">
                <StatusBadge type="status" value={ticketQuery.data.status} />
                <StatusBadge type="priority" value={ticketQuery.data.priority} />
              </div>
            </div>

            <dl className="detail-grid">
              <div>
                <dt>Responsavel</dt>
                <dd>{responsible?.name ?? `#${ticketQuery.data.responsible_id}`}</dd>
              </div>
              <div>
                <dt>Aberto em</dt>
                <dd>{formatDate(ticketQuery.data.created_at)}</dd>
              </div>
              <div>
                <dt>Ultima atualizacao</dt>
                <dd>{formatDate(ticketQuery.data.updated_at)}</dd>
              </div>
            </dl>

            <div className="form-actions">
              <button
                className="button button-danger"
                type="button"
                onClick={handleDelete}
                disabled={deleteMutation.isPending}
              >
                <Trash2 size={18} />
                {deleteMutation.isPending ? "Removendo..." : "Remover"}
              </button>
              <Link className="button button-primary" to={`/tickets/${ticketQuery.data.id}/edit`}>
                <Edit size={18} />
                Editar chamado
              </Link>
            </div>
          </>
        ) : null}
      </div>
    </section>
  );
}
