export type ApiError = { codigo?: string; mensaje: string };
export type Envelope<T> = { ok: true; datos: T } | { ok: false; error: ApiError };

export type Usuario = { id: number; usuario: string; rol: "cliente" | "profesional" };
export type Profesional = { id: number; nombre: string; especialidades: string; horario: string };
export type Servicio = { codigo: string; nombre: string; monto_centavos: number };
export type Turno = {
  id: number;
  profesional_id: number;
  cliente_id: number | null;
  cliente: string;
  servicio: string;
  servicio_codigo?: string | null;
  estado: "solicitado" | "en_cola" | "avisado" | "en_atencion" | "finalizado" | "cancelado" | "pagado";
  canal: "app" | "presencial";
  hora_solicitud: string;
  avisado_en: string | null;
  monto_centavos?: number | null;
};
export type Pago = {
  turno_id: number;
  estado: "pendiente" | "aprobado" | "rechazado";
  monto: number;
  cupon: string;
  monto_cobrado: number;
  motivo: string;
};

const apiBase = (import.meta.env.VITE_API_URL || "http://localhost:8083").replace(/\/$/, "");
const tokenKey = "barbershift.sesion";

export function tokenActual(): string | null {
  return sessionStorage.getItem(tokenKey);
}

export function guardarToken(token: string) {
  sessionStorage.setItem(tokenKey, token);
}

export function cerrarSesion() {
  sessionStorage.removeItem(tokenKey);
}

export function apiURL(path: string) {
  return `${apiBase}${path}`;
}

export async function api<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers);
  if (init.body && !headers.has("Content-Type")) headers.set("Content-Type", "application/json");
  const token = tokenActual();
  if (token) headers.set("Authorization", `Bearer ${token}`);
  let response: Response;
  try {
    response = await fetch(apiURL(path), { ...init, headers });
  } catch {
    throw new Error("No pudimos conectar con Barbershift. Revisa tu conexión e inténtalo otra vez.");
  }
  let data: unknown;
  const text = await response.text();
  try {
    data = text ? JSON.parse(text) : null;
  } catch {
    if (response.ok) throw new Error("Recibimos una respuesta que no pudimos leer. Inténtalo otra vez.");
    throw new Error(messageForStatus(response.status));
  }
  if (!response.ok) {
    const envelope = data as { error?: ApiError | string };
    const message = typeof envelope?.error === "string" ? envelope.error : envelope?.error?.mensaje;
    throw new Error(message || (path === "/login" && response.status === 401 ? "Usuario o contraseña incorrectos." : messageForStatus(response.status)));
  }
  if (data && typeof data === "object" && "ok" in data) {
    const envelope = data as Envelope<T>;
    if (!envelope.ok) throw new Error(envelope.error.mensaje || "No pudimos completar esta acción.");
    return envelope.datos;
  }
  return data as T;
}

function messageForStatus(status: number) {
  if (status === 401) return "Tu sesión terminó. Ingresa otra vez para continuar.";
  if (status === 403) return "Tu cuenta no tiene permiso para hacer esto.";
  if (status === 404) return "No encontramos la información que buscas.";
  if (status === 409) return "Ya hay una operación en curso. Espera un momento y revisa el resultado.";
  if (status === 422) return "Revisa los datos e inténtalo otra vez.";
  if (status === 429) return "Has llegado al límite por ahora. Inténtalo más tarde.";
  return "No pudimos completar esta acción. Inténtalo de nuevo.";
}

export function sesionWS(): WebSocket {
  const token = tokenActual();
  const wsBase = apiBase.replace(/^http/, "ws");
  return new WebSocket(`${wsBase}/ws?token=${encodeURIComponent(token || "")}`);
}
