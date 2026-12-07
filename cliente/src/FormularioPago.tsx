import { useEffect, useRef, useState } from "react";
import type { FormEvent } from "react";
import { api, ErrorHTTP } from "./api";

type Metodo = "aprobacion" | "rechazo";
type Resumen = {
  moneda: string;
  monto_centavos: number;
  cupon_aplicable: string | null;
  descuento_centavos: number;
  total_centavos: number;
};
type Intento = {
  intento_id: string;
  estado: "pendiente" | "aprobado" | "rechazado";
  moneda: string;
  monto_centavos: number;
  cupon: string | null;
  descuento_centavos: number;
  total_centavos: number;
};
type Pago = {
  turno_id: number;
  estado_turno: string;
  puede_confirmar: boolean;
  resumen: Resumen | null;
  intento: Intento | null;
};
type Confirmacion = { clave: string; metodo_prueba: Metodo; cupon?: string };

function leerConfirmacion(key: string): Confirmacion | null {
  try {
    const p = JSON.parse(sessionStorage.getItem(key) || "null") as Confirmacion | null;
    if (p && typeof p.clave === "string" &&
      (p.metodo_prueba === "aprobacion" || p.metodo_prueba === "rechazo") &&
      (p.cupon === undefined || p.cupon === "BIENVENIDA10")) return p;
  } catch { /* El pago puede consultarse aunque no haya almacenamiento local. */ }
  return null;
}
function guardarConfirmacion(key: string, p: Confirmacion | null) {
  try {
    if (p) sessionStorage.setItem(key, JSON.stringify(p));
    else sessionStorage.removeItem(key);
  } catch { /* La clave sigue disponible mientras esté abierto el formulario. */ }
}
const moneda = new Intl.NumberFormat("es-EC", { style: "currency", currency: "USD" });
const usd = (centavos: number) => moneda.format(centavos / 100);

export function FormularioPago({ turnoId, usuarioId, revision, actualizarTurnos }: {
  turnoId: number;
  usuarioId: number;
  revision: number;
  actualizarTurnos: () => void;
}) {
  const ruta = `/turnos/${turnoId}/pago`;
  const storage = `barbershift.pago.${usuarioId}.${turnoId}`;
  const [datos, setDatos] = useState<Pago | null>(null);
  const [intentoLocal, setIntentoLocal] = useState(() => leerConfirmacion(storage));
  const [metodo, setMetodo] = useState<Metodo>("aprobacion");
  const [aplicarCupon, setAplicarCupon] = useState(false);
  const [enviando, setEnviando] = useState(false);
  const [error, setError] = useState("");
  const [consulta, consultar] = useState(0);
  const enCurso = useRef(false);
  const estado = datos?.intento?.estado;

  useEffect(() => {
    if (enviando) return;
    const control = new AbortController();
    api<Pago>(ruta, { signal: control.signal }).then((respuesta) => {
      if (!control.signal.aborted && !enCurso.current) setDatos(respuesta);
    }).catch((e: Error) => {
      if (!control.signal.aborted && !enCurso.current) setError(e.message);
    });
    return () => control.abort();
  }, [ruta, revision, consulta, enviando]);

  useEffect(() => {
    if (estado !== "pendiente" || enviando) return;
    const timer = window.setInterval(() => consultar((n) => n + 1), 3000);
    return () => window.clearInterval(timer);
  }, [estado, enviando]);

  useEffect(() => {
    if (estado === "aprobado") actualizarTurnos();
  }, [estado, actualizarTurnos]);

  async function confirmar(e: FormEvent) {
    e.preventDefault();
    if (enCurso.current || (!intentoLocal && !datos?.puede_confirmar)) return;
    const cupon = aplicarCupon ? datos?.resumen?.cupon_aplicable : undefined;
    const solicitud = intentoLocal ?? {
      clave: crypto.randomUUID(),
      metodo_prueba: metodo,
      ...(cupon ? { cupon } : {}),
    };
    enCurso.current = true;
    setEnviando(true);
    setError("");
    setIntentoLocal(solicitud);
    guardarConfirmacion(storage, solicitud);
    try {
      const { clave, ...cuerpo } = solicitud;
      const respuesta = await api<Pago>(ruta, {
        method: "POST",
        headers: { "Idempotency-Key": clave },
        body: JSON.stringify(cuerpo),
      });
      setDatos(respuesta);
      setIntentoLocal(null);
      guardarConfirmacion(storage, null);
      setAplicarCupon(false);
    } catch (e) {
      const mensaje = e instanceof Error ? e.message : "No pudimos confirmar el pago.";
      if (e instanceof ErrorHTTP && [400, 401, 403, 404, 409, 422].includes(e.estado)) {
        setIntentoLocal(null);
        guardarConfirmacion(storage, null);
        setAplicarCupon(false);
        setError(mensaje);
      } else {
        setError(`${mensaje} Reenvía la misma confirmación para recuperar su resultado.`);
      }
    } finally {
      enCurso.current = false;
      setEnviando(false);
    }
  }

  const resumen = datos?.resumen;
  const intento = datos?.intento;
  const cupon = resumen?.cupon_aplicable;
  const puedeEnviar = intentoLocal !== null || datos?.puede_confirmar;
  const total = resumen && (aplicarCupon && cupon ? resumen.total_centavos : resumen.monto_centavos);

  return <form className="form-stack" onSubmit={confirmar}>
    <p className="test-payment-label">Pago simulado · No se realizará un cargo real</p>
    {error && <p role="alert" className="friendly-error">{error}</p>}
    {(!datos && !error) && <p role="status">Consultando el pago…</p>}
    {intento && <div aria-live="polite">
      <div className="price-row">
        <span>{estado === "aprobado" ? "Pago aprobado" : estado === "rechazado" ? "Pago rechazado" : "Pago pendiente"}</span>
        <strong>{usd(intento.total_centavos)}</strong>
      </div>
      {intento.cupon && <p className="coupon-applied">{intento.cupon} · descuento de {usd(intento.descuento_centavos)}</p>}
      {estado === "pendiente" && <p>La solicitud ya está en la cola. Puedes cerrar esta ventana y volver a consultar.</p>}
      {estado === "aprobado" && <p>Comprobante simulado · turno #{turnoId} <small>{intento.intento_id}</small></p>}
      {estado === "rechazado" && <p>El turno sigue finalizado. Puedes confirmar otro intento.</p>}
    </div>}
    {datos && !intento && !datos.puede_confirmar && <p>Este turno aún no admite un pago.</p>}
    {resumen && datos?.puede_confirmar && !intentoLocal && <>
      {cupon && <label className="check-row">
        <input type="checkbox" checked={aplicarCupon} disabled={enviando}
          onChange={(e) => setAplicarCupon(e.target.checked)} />
        Aplicar {cupon} · ahorras {usd(resumen.descuento_centavos)}
      </label>}
      <div className="price-row total-row"><span>Total</span><strong>{usd(total ?? resumen.monto_centavos)}</strong></div>
      <label>Resultado de la simulación
        <select value={metodo} disabled={enviando} onChange={(e) => setMetodo(e.target.value as Metodo)}>
          <option value="aprobacion">Simular aprobación</option>
          <option value="rechazo">Simular rechazo</option>
        </select>
      </label>
    </>}
    {puedeEnviar && <button className="button button-wide" disabled={enviando}>
      {enviando ? "Confirmando…" : intentoLocal ? "Reenviar confirmación" : estado === "rechazado" ? "Reintentar pago" : "Confirmar pago simulado"}
    </button>}
    {(!datos || estado === "pendiente") && error && <button type="button" className="action-link" onClick={() => {
      setError("");
      consultar((n) => n + 1);
    }}>Consultar de nuevo</button>}
  </form>;
}
