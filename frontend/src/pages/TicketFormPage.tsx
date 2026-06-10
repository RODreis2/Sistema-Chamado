import { useEffect, useState } from "react";
import { Link, useNavigate, useParams } from "react-router-dom";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { ArrowLeft, Check, Plus, Save, UserRound, X } from "lucide-react";
import { useForm } from "react-hook-form";
import { z } from "zod";
import { Field } from "../components/Field";
import { createResponsible, createTicket, getTicket, listResponsibles, updateTicket } from "../services/api";
import type { AssignmentMode, TicketPayload, TicketPriority, TicketStatus } from "../types/api";

const ticketSchema = z
  .object({
    title: z.string().trim().min(3, "Informe um titulo com pelo menos 3 caracteres"),
    description: z.string().trim().min(10, "Informe uma descricao com pelo menos 10 caracteres"),
    priority: z.enum(["low", "medium", "high"]),
    status: z.enum(["open", "in_progress", "resolved", "closed"]),
    assignment_mode: z.enum(["auto", "manual"]),
    responsible_id: z.string()
  })
  .superRefine((values, context) => {
    if (values.assignment_mode === "manual" && values.responsible_id === "") {
      context.addIssue({
        code: z.ZodIssueCode.custom,
        message: "Selecione um responsavel",
        path: ["responsible_id"]
      });
    }
  });

type TicketFormValues = z.infer<typeof ticketSchema>;

type TicketFormPageProps = {
  mode: "create" | "edit";
};

const defaultValues: TicketFormValues = {
  title: "",
  description: "",
  priority: "medium",
  status: "open",
  assignment_mode: "auto",
  responsible_id: ""
};

export function TicketFormPage({ mode }: TicketFormPageProps) {
  const navigate = useNavigate();
  const params = useParams();
  const queryClient = useQueryClient();
  const ticketID = Number(params.id);
  const isEditing = mode === "edit";
  const [newResponsibleName, setNewResponsibleName] = useState("");
  const [isResponsiblePickerOpen, setIsResponsiblePickerOpen] = useState(false);

  const responsiblesQuery = useQuery({
    queryKey: ["responsibles"],
    queryFn: listResponsibles
  });

  const ticketQuery = useQuery({
    queryKey: ["tickets", ticketID],
    queryFn: () => getTicket(ticketID),
    enabled: isEditing && Number.isFinite(ticketID)
  });

  const {
    register,
    handleSubmit,
    reset,
    setValue,
    watch,
    formState: { errors }
  } = useForm<TicketFormValues>({
    resolver: zodResolver(ticketSchema),
    defaultValues
  });

  const assignmentMode = watch("assignment_mode");
  const responsibleID = watch("responsible_id");
  const selectedResponsible = (responsiblesQuery.data ?? []).find((responsible) => String(responsible.id) === responsibleID);

  useEffect(() => {
    if (!ticketQuery.data) return;

    reset({
      title: ticketQuery.data.title,
      description: ticketQuery.data.description,
      priority: ticketQuery.data.priority,
      status: ticketQuery.data.status,
      assignment_mode: "manual",
      responsible_id: String(ticketQuery.data.responsible_id)
    });
  }, [reset, ticketQuery.data]);

  const saveTicketMutation = useMutation({
    mutationFn: (payload: TicketPayload) => {
      if (isEditing) {
        return updateTicket(ticketID, payload);
      }

      return createTicket(payload);
    },
    onSuccess: async () => {
      await queryClient.invalidateQueries({ queryKey: ["tickets"] });
      navigate("/");
    }
  });

  const createResponsibleMutation = useMutation({
    mutationFn: createResponsible,
    onSuccess: async (responsible) => {
      setNewResponsibleName("");
      await queryClient.invalidateQueries({ queryKey: ["responsibles"] });
      setValue("assignment_mode", "manual", { shouldDirty: true, shouldValidate: true });
      setValue("responsible_id", String(responsible.id), { shouldDirty: true, shouldValidate: true });
    }
  });

  function onSubmit(values: TicketFormValues) {
    const payload: TicketPayload = {
      title: values.title.trim(),
      description: values.description.trim(),
      priority: values.priority as TicketPriority,
      status: values.status as TicketStatus,
      assignment_mode: values.assignment_mode as AssignmentMode,
      responsible_id: values.assignment_mode === "manual" ? Number(values.responsible_id) : null
    };

    saveTicketMutation.mutate(payload);
  }

  function createResponsibleFromForm() {
    const name = newResponsibleName.trim();
    if (name.length < 2) return;

    createResponsibleMutation.mutate({ name });
  }

  function switchToManualAssignment() {
    if (assignmentMode !== "manual") {
      setValue("assignment_mode", "manual", { shouldDirty: true, shouldValidate: true });
    }
  }

  function selectResponsible(id: number) {
    setValue("assignment_mode", "manual", { shouldDirty: true, shouldValidate: true });
    setValue("responsible_id", String(id), { shouldDirty: true, shouldValidate: true });
    setIsResponsiblePickerOpen(false);
  }

  return (
    <section className="page-stack">
      <div className="page-title-row">
        <div>
          <h2>{isEditing ? "Editar chamado" : "Novo chamado"}</h2>
          <p>{isEditing ? "Atualize status, prioridade e responsavel." : "Registre uma nova demanda interna."}</p>
        </div>
        <Link className="button button-ghost" to="/">
          <ArrowLeft size={18} />
          Voltar
        </Link>
      </div>

      <form className="form-panel" onSubmit={handleSubmit(onSubmit)}>
        {ticketQuery.isLoading ? <div className="empty-state">Carregando chamado...</div> : null}
        {ticketQuery.isError ? <div className="error-state">{ticketQuery.error.message}</div> : null}
        {saveTicketMutation.isError ? <div className="error-state">{saveTicketMutation.error.message}</div> : null}
        {createResponsibleMutation.isError ? (
          <div className="error-state">{createResponsibleMutation.error.message}</div>
        ) : null}

        <div className="form-grid">
          <Field label="Titulo" error={errors.title?.message}>
            <input {...register("title")} placeholder="Ex: Impressora nao funciona" />
          </Field>

          <Field label="Prioridade" error={errors.priority?.message}>
            <select {...register("priority")}>
              <option value="low">Baixa</option>
              <option value="medium">Media</option>
              <option value="high">Alta</option>
            </select>
          </Field>

          <Field label="Status" error={errors.status?.message}>
            <select {...register("status")}>
              <option value="open">Aberto</option>
              <option value="in_progress">Em andamento</option>
              <option value="resolved">Resolvido</option>
              <option value="closed">Fechado</option>
            </select>
          </Field>

          <Field label="Atribuicao" error={errors.assignment_mode?.message}>
            <div className="segmented">
              <label>
                <input type="radio" value="auto" {...register("assignment_mode")} />
                Automatica
              </label>
              <label>
                <input type="radio" value="manual" {...register("assignment_mode")} />
                Manual
              </label>
            </div>
          </Field>

          <Field label="Responsavel" error={errors.responsible_id?.message}>
            <input type="hidden" {...register("responsible_id")} />
            <button
              className="responsible-picker-trigger"
              type="button"
              onClick={() => {
                switchToManualAssignment();
                setIsResponsiblePickerOpen(true);
              }}
            >
              <span>
                {selectedResponsible ? selectedResponsible.name : "Selecionar responsavel existente"}
              </span>
              <UserRound size={18} />
            </button>
          </Field>

          <Field label="Novo responsavel">
            <div className="inline-create">
              <input
                value={newResponsibleName}
                onChange={(event) => setNewResponsibleName(event.target.value)}
                placeholder="Ex: Mariana Costa"
              />
              <button
                className="button button-secondary"
                type="button"
                onClick={createResponsibleFromForm}
                disabled={createResponsibleMutation.isPending || newResponsibleName.trim().length < 2}
              >
                <Plus size={18} />
                {createResponsibleMutation.isPending ? "Adicionando..." : "Adicionar"}
              </button>
            </div>
          </Field>

          <Field label="Descricao" error={errors.description?.message}>
            <textarea {...register("description")} rows={6} placeholder="Descreva o problema ou solicitacao" />
          </Field>
        </div>

        <div className="form-actions">
          <Link className="button button-ghost" to="/">
            Cancelar
          </Link>
          <button className="button button-primary" type="submit" disabled={saveTicketMutation.isPending}>
            <Save size={18} />
            {saveTicketMutation.isPending ? "Salvando..." : "Salvar"}
          </button>
        </div>
      </form>

      {isResponsiblePickerOpen ? (
        <div className="modal-backdrop" role="presentation" onMouseDown={() => setIsResponsiblePickerOpen(false)}>
          <div
            className="modal-panel"
            role="dialog"
            aria-modal="true"
            aria-labelledby="responsible-picker-title"
            onMouseDown={(event) => event.stopPropagation()}
          >
            <div className="modal-header">
              <div>
                <h3 id="responsible-picker-title">Usar responsavel existente</h3>
                <p>Escolha uma pessoa ja cadastrada para este chamado.</p>
              </div>
              <button
                className="icon-button"
                type="button"
                onClick={() => setIsResponsiblePickerOpen(false)}
                aria-label="Fechar"
              >
                <X size={18} />
              </button>
            </div>

            <div className="picker-list">
              {responsiblesQuery.isLoading ? <div className="empty-state">Carregando responsaveis...</div> : null}
              {responsiblesQuery.isError ? <div className="error-state">{responsiblesQuery.error.message}</div> : null}
              {!responsiblesQuery.isLoading && !responsiblesQuery.isError && (responsiblesQuery.data?.length ?? 0) === 0 ? (
                <div className="empty-state">Nenhum responsavel cadastrado.</div>
              ) : null}
              {(responsiblesQuery.data ?? []).map((responsible) => {
                const isSelected = String(responsible.id) === responsibleID;

                return (
                  <button
                    className="picker-option"
                    type="button"
                    key={responsible.id}
                    onClick={() => selectResponsible(responsible.id)}
                  >
                    <span className="responsible-avatar" aria-hidden="true">
                      <UserRound size={18} />
                    </span>
                    <span>{responsible.name}</span>
                    {isSelected ? <Check size={18} /> : null}
                  </button>
                );
              })}
            </div>
          </div>
        </div>
      ) : null}
    </section>
  );
}
