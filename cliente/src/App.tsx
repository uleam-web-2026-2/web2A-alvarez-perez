import { useCallback, useEffect, useState } from "react";
import type { FormEvent, ReactNode } from "react";
import { api, cerrarSesion, guardarToken, sesionWS, tokenActual } from "./api";
import type { Profesional, Servicio, Turno, Usuario } from "./api";
import { FormularioPago } from "./FormularioPago";

const pagosHabilitados = import.meta.env.VITE_PAGOS_HABILITADOS === "true";

type Pantalla = "turnos" | "cola" | "clientes" | "horarios" | "reportes" | "avisos";
type AvisoRecibido = { id: number; tipo: string; estado?: string; recibidoEn: string };
type EstadoCarga<T> = { estado: "cargando" } | { estado: "error"; mensaje: string } | { estado: "listo"; datos: T };

function nombreVisible(nombre: string) {
  return nombre.replace(/\s*\(demostraci[oó]n\)\s*$/i, "");
}

const nombreEstado: Record<string, string> = {
  solicitado: "Solicitud recibida", en_cola: "En cola", avisado: "Te estamos esperando",
  en_atencion: "Atención en curso", finalizado: "Servicio finalizado", cancelado: "Cancelado", pagado: "Pagado",
};

function origenInicial() {
  const ref = new URLSearchParams(window.location.search).get("ref");
  if (!ref) return sessionStorage.getItem("barbershift.origen") || "";
  sessionStorage.setItem("barbershift.origen", ref.slice(0, 50));
  return ref.slice(0, 50);
}

export function App() {
  const [ruta, setRuta] = useState(window.location.pathname);
  const [sesion, setSesion] = useState<Usuario | null>(null);
  const [sesionLista, setSesionLista] = useState(!tokenActual());
  const [origen] = useState(origenInicial);
  const [aviso, setAviso] = useState("");

  const navegar = useCallback((a: string) => {
    window.history.pushState({}, "", a);
    setRuta(a);
    setAviso("");
    window.scrollTo({ top: 0, behavior: "smooth" });
  }, []);

  useEffect(() => {
    const pop = () => setRuta(window.location.pathname);
    window.addEventListener("popstate", pop);
    return () => window.removeEventListener("popstate", pop);
  }, []);

  useEffect(() => {
    const visita = sessionStorage.getItem("barbershift.visita") || crypto.randomUUID();
    sessionStorage.setItem("barbershift.visita", visita);
    const yaEnviada = sessionStorage.getItem("barbershift.llegada-enviada");
    if (!yaEnviada && origen) {
      void api("/eventos/llegada", { method: "POST", body: JSON.stringify({ visita_id: visita, origen }) })
        .then(() => sessionStorage.setItem("barbershift.llegada-enviada", "si"))
        .catch(() => undefined);
    }
  }, [origen]);

  useEffect(() => {
    if (!tokenActual()) return;
    let activo = true;
    api<Usuario>("/sesion").then((u) => { if (activo) setSesion(u); })
      .catch(() => { if (activo) { cerrarSesion(); setSesion(null); } })
      .finally(() => { if (activo) setSesionLista(true); });
    return () => { activo = false; };
  }, []);

  const entrar = (u: Usuario) => { setSesion(u); setSesionLista(true); navegar("/panel"); };
  const salir = () => { cerrarSesion(); setSesion(null); navegar("/"); };

  if (!sesionLista) return <FullState texto="Estamos preparando tu espacio…" />;

  return (
    <>
      <header className="topbar">
        <button className="brand" onClick={() => navegar("/")} aria-label="Ir al inicio">
          <span className="brand-mark">B</span><span>barber<span className="brand-light">shift</span><small>MANTA · ECUADOR</small></span>
        </button>
        <nav aria-label="Navegación principal">
          <a href="/" onClick={(e) => { e.preventDefault(); navegar("/"); }}>Inicio</a>
          <a href="/privacidad" onClick={(e) => { e.preventDefault(); navegar("/privacidad"); }}>Privacidad</a>
          {sesion ? <><span className="user-pill">{sesion.usuario} <i>{sesion.rol}</i></span><button className="link-button" onClick={salir}>Salir</button></> :
            <><a href="/ingresar" onClick={(e) => { e.preventDefault(); navegar("/ingresar"); }}>Ingresar</a><button className="button button-small" onClick={() => navegar("/registro")}>Crear cuenta <span>↗</span></button></>}
        </nav>
      </header>

      {aviso && <div className="toast" role="status">{aviso}<button onClick={() => setAviso("")} aria-label="Cerrar aviso">×</button></div>}

      {ruta === "/privacidad" ? <Privacidad /> : ruta === "/ingresar" ? <Acceso modo="ingresar" origen={origen} entrar={entrar} navegar={navegar} /> :
        ruta === "/registro" ? <Acceso modo="registro" origen={origen} entrar={entrar} navegar={navegar} /> :
        sesion && ruta.startsWith("/panel") ? <Panel sesion={sesion} navegar={navegar} setAviso={setAviso} abrirSolicitudInicial={ruta === "/panel/solicitar"} /> :
          <Inicio navegar={navegar} sesion={sesion} />}

      <footer className="footer"><span>Barbershift · Manta</span><span>Una atención con tiempo para ti</span><a href="/privacidad" onClick={(e) => { e.preventDefault(); navegar("/privacidad"); }}>Aviso de privacidad</a></footer>
    </>
  );
}

function Inicio({ navegar, sesion }: { navegar: (ruta: string) => void; sesion: Usuario | null }) {
  const [profesionales, setProfesionales] = useState<EstadoCarga<Profesional[]>>({ estado: "cargando" });
  const [servicios, setServicios] = useState<EstadoCarga<Servicio[]>>({ estado: "cargando" });
  useEffect(() => {
    api<Profesional[]>("/profesionales").then((datos) => setProfesionales({ estado: "listo", datos })).catch((e: Error) => setProfesionales({ estado: "error", mensaje: e.message }));
    api<Servicio[]>("/servicios").then((datos) => setServicios({ estado: "listo", datos })).catch((e: Error) => setServicios({ estado: "error", mensaje: e.message }));
  }, []);
  return <main>
    <section className="hero wrap">
      <div className="hero-copy"><p className="eyebrow"><span className="dot" /> TU BARBERÍA, A TU RITMO</p><h1>Un buen corte<br />empieza con <em>tiempo.</em></h1>
        <p className="hero-lead">Elige a tu profesional, solicita tu turno y sigue cada momento de tu atención desde un solo lugar.</p>
        <div className="hero-actions"><button className="button" onClick={() => navegar(sesion ? "/panel/solicitar" : "/registro")}>Solicitar un turno <span>↗</span></button><button className="text-action" onClick={() => document.getElementById("servicios")?.scrollIntoView({ behavior: "smooth" })}>Conoce nuestros servicios <span>↓</span></button></div>
        <div className="hero-note"><span>✦</span> Atención personal en Manta</div>
      </div>
      <div className="hero-visual" aria-label="Sillón de barbería en un espacio cálido">
        <div className="sun-shape" /><div className="visual-label"><span className="visual-number">01</span><span>Tu momento<br />comienza aquí</span></div>
        <div className="chair"><div className="chair-head"/><div className="chair-back"/><div className="chair-seat"/><div className="chair-arm left"/><div className="chair-arm right"/><div className="chair-post"/><div className="chair-base"/></div>
        <div className="visual-side">BARBERSHIFT · MANTA</div>
      </div>
    </section>
    <section className="service-section" id="servicios"><div className="wrap"><div className="section-heading"><div><p className="eyebrow">LO ESENCIAL, BIEN HECHO</p><h2>Tu estilo, en buenas manos.</h2></div><p>Un servicio atento empieza con una elección sencilla.</p></div>
      {servicios.estado === "cargando" ? <p className="loading-line">Cargando servicios…</p> : servicios.estado === "error" ? <FriendlyError texto={servicios.mensaje} /> : servicios.datos.length === 0 ? <EmptyState titulo="Estamos preparando el catálogo" detalle="Vuelve pronto para conocer los servicios disponibles." /> :
        <div className="service-grid">{servicios.datos.map((s, i) => <article className="service-card" key={s.codigo}><div className="service-symbol">{["✦", "◌", "〰"][i % 3]}</div><p className="service-index">0{i + 1} / SERVICIO</p><h3>{nombreVisible(s.nombre)}</h3><p>Una atención cuidada, pensada para ti.</p></article>)}</div>}
      {profesionales.estado === "listo" && profesionales.datos.length > 0 && <p className="availability-note">{profesionales.datos.length} profesionales te esperan en Manta.</p>}
    </div></section>
    <section className="steps-section wrap"><div className="steps-intro"><p className="eyebrow">ASÍ DE SIMPLE</p><h2>De la idea<br />al sillón.</h2></div><div className="steps"><article><span>01</span><h3>Elige tu servicio</h3><p>Explora el catálogo y encuentra lo que va contigo.</p></article><article><span>02</span><h3>Solicita tu turno</h3><p>Selecciona un profesional. Te avisaremos cuando sea tu momento.</p></article><article><span>03</span><h3>Disfruta la atención</h3><p>Sigue el avance de tu turno desde la aplicación.</p></article></div></section>
    <section className="closing-cta"><div className="wrap closing-inner"><p className="eyebrow">TU PRÓXIMO CORTE TE ESPERA</p><h2>Haz espacio para ti.</h2><button className="button button-light" onClick={() => navegar(sesion ? "/panel/solicitar" : "/registro")}>Empezar ahora <span>↗</span></button></div></section>
  </main>;
}

function Acceso({ modo, origen, entrar, navegar }: { modo: "ingresar" | "registro"; origen: string; entrar: (u: Usuario) => void; navegar: (ruta: string) => void }) {
  const registro = modo === "registro";
  const [usuario, setUsuario] = useState("");
  const [clave, setClave] = useState("");
  const [aceptaContacto, setAceptaContacto] = useState(false);
  const [carga, setCarga] = useState(false);
  const [error, setError] = useState("");
  async function enviar(e: FormEvent) {
    e.preventDefault(); setError(""); setCarga(true);
    let cuentaCreada = false;
    const usuarioNormalizado = usuario.trim().toLowerCase();
    try {
      if (registro) {
        await api<Usuario>("/registro", { method: "POST", body: JSON.stringify({ usuario: usuarioNormalizado, clave, origen: origen || undefined, acepta_contacto: aceptaContacto }) });
        cuentaCreada = true;
      }
      const inicio = await api<{ token: string }>("/login", { method: "POST", body: JSON.stringify({ usuario: usuarioNormalizado, clave }) });
      guardarToken(inicio.token);
      const cuenta = await api<Usuario>("/sesion");
      entrar(cuenta);
    } catch (e) { setError(cuentaCreada ? "Tu cuenta fue creada, pero no pudimos iniciar sesión. Selecciona Ingresar y usa tus datos." : e instanceof Error ? e.message : "No pudimos continuar. Revisa tus datos e inténtalo de nuevo."); }
    finally { setCarga(false); }
  }
  return <main className="auth-page wrap"><div className="auth-aside"><p className="eyebrow">BARBERSHIFT · MANTA</p><h1>{registro ? <>Tu momento<br />empieza <em>aquí.</em></> : <>Qué gusto<br />tenerte <em>de vuelta.</em></>}</h1><p>Un espacio sencillo para elegir, solicitar y seguir tu turno.</p><div className="auth-decoration">✳</div></div>
    <section className="auth-card"><p className="eyebrow">{registro ? "CREA TU CUENTA" : "INGRESA A TU ESPACIO"}</p><h2>{registro ? "Empecemos." : "Hola de nuevo."}</h2><p className="muted">{registro ? "Solo necesitamos lo esencial para comenzar." : "Escribe los datos de tu cuenta."}</p>
      <form onSubmit={enviar} className="form-stack"><label>Usuario<input autoComplete="username" required minLength={3} maxLength={40} pattern="[A-Za-z0-9_]{3,40}" title="Usa de 3 a 40 letras sin acentos, números o guion bajo." value={usuario} onChange={(e) => setUsuario(e.target.value)} placeholder="Tu usuario" />{registro && <small>De 3 a 40 letras sin acentos, números o guion bajo.</small>}</label><label>Contraseña<input type="password" autoComplete={registro ? "new-password" : "current-password"} required minLength={8} value={clave} onChange={(e) => setClave(e.target.value)} placeholder="Al menos 8 caracteres" /></label>
        {registro && <><label className="check-row"><input type="checkbox" checked={aceptaContacto} onChange={(e) => setAceptaContacto(e.target.checked)} />Acepto que me contacten para una consulta breve sobre mi experiencia. (Opcional)</label><p className="privacy-link">Al continuar aceptas consultar nuestro <a href="/privacidad" onClick={(e) => { e.preventDefault(); navegar("/privacidad"); }}>aviso de privacidad</a>.</p></>}
        {error && <FriendlyError texto={error} />}
        <button className="button button-wide" disabled={carga}>{carga ? "Un momento…" : registro ? "Crear cuenta" : "Ingresar"}<span>↗</span></button>
      </form>
      <p className="auth-switch">{registro ? "¿Ya tienes cuenta?" : "¿Primera vez por aquí?"} <button onClick={() => navegar(registro ? "/ingresar" : "/registro")}>{registro ? "Ingresar" : "Crear cuenta"}</button></p>
    </section></main>;
}

function Panel({ sesion, navegar, setAviso, abrirSolicitudInicial }: { sesion: Usuario; navegar: (ruta: string) => void; setAviso: (s: string) => void; abrirSolicitudInicial: boolean }) {
  const [pantalla, setPantalla] = useState<Pantalla>("turnos");
  const [revision, setRevision] = useState(0);
  const [ws, setWs] = useState("conectando");
  const [mostrarAlta, setMostrarAlta] = useState(abrirSolicitudInicial);
  const cambiarAlta = (abierto: boolean) => {
    setMostrarAlta(abierto);
    if (!abierto && abrirSolicitudInicial) navegar("/panel");
  };
  const avisosKey = `barbershift.avisos.${sesion.id}`;
  const [avisos, setAvisos] = useState<AvisoRecibido[]>(() => { try { const data = JSON.parse(localStorage.getItem(avisosKey) || "[]"); return Array.isArray(data) ? data : []; } catch { return []; } });
  useEffect(() => { if (abrirSolicitudInicial) setMostrarAlta(true); }, [abrirSolicitudInicial]);
  const actualizar = useCallback(() => setRevision((n) => n + 1), []);
  useEffect(() => {
    let viva = true;
    let socket: WebSocket | null = null;
    let espera = 1200;
    let temporizador: number | undefined;
    const conectar = () => {
      if (!viva) return;
      socket = sesionWS();
      socket.onopen = () => { espera = 1200; if (viva) { setWs("conectado"); actualizar(); } };
      socket.onmessage = (evento) => {
        try {
          const datos = JSON.parse(evento.data) as { tipo?: string; id?: number; estado?: string };
          if (datos.tipo === "estado_cambiado" || datos.tipo === "turno_nuevo" || datos.tipo === "pago_aprobado" || datos.tipo === "pago_rechazado" || datos.tipo === "pago_actualizado") {
            actualizar();
            if (typeof datos.id === "number") {
              const nuevo: AvisoRecibido = { id: datos.id, tipo: datos.tipo, estado: datos.estado, recibidoEn: new Date().toISOString() };
              setAvisos((anteriores) => { const siguientes = [nuevo, ...anteriores].slice(0, 100); try { localStorage.setItem(avisosKey, JSON.stringify(siguientes)); } catch { /* El historial sigue disponible durante esta sesión. */ } return siguientes; });
            }
            setAviso(datos.tipo.startsWith("pago_") ? "Tu pago se actualizó." : "Hay novedades en tu turno.");
          }
        } catch { /* Se ignora un aviso incompleto; la consulta REST recupera los datos. */ }
      };
      socket.onclose = () => { if (viva) { setWs("reconectando"); temporizador = window.setTimeout(conectar, espera); espera = Math.min(espera * 2, 12000); } };
      socket.onerror = () => socket?.close();
    };
    conectar();
    return () => { viva = false; if (temporizador) window.clearTimeout(temporizador); socket?.close(); };
  }, [actualizar, setAviso, avisosKey]);

  const nav: { id: Pantalla; nombre: string; icono: string }[] = [
    { id: "turnos", nombre: sesion.rol === "cliente" ? "Mis turnos" : "Cola de hoy", icono: "◷" },
    { id: "avisos", nombre: "Avisos", icono: "♧" },
    ...(sesion.rol === "profesional" ? [{ id: "clientes" as Pantalla, nombre: "Clientes", icono: "◎" }, { id: "horarios" as Pantalla, nombre: "Horarios", icono: "▦" }, { id: "reportes" as Pantalla, nombre: "Reportes", icono: "↗" }] : []),
  ];
  return <main className="dashboard wrap"><aside className="side-nav"><p className="eyebrow">TU ESPACIO</p><div className="account-card"><div className="avatar">{sesion.usuario.slice(0, 1).toUpperCase()}</div><div><strong>{sesion.usuario}</strong><small>{sesion.rol === "profesional" ? "Profesional" : "Cliente"}</small></div></div><nav aria-label="Secciones de tu espacio">{nav.map((n) => <button key={n.id} className={pantalla === n.id ? "selected" : ""} onClick={() => setPantalla(n.id)}><span>{n.icono}</span>{n.nombre}<b>›</b></button>)}</nav><div className="live-status"><span className={ws === "conectado" ? "pulse online" : "pulse"} />{ws === "conectado" ? "Avisos en vivo activos" : "Recuperando conexión…"}</div><a className="side-privacy" href="/privacidad" onClick={(e) => { e.preventDefault(); navegar("/privacidad"); }}>Privacidad y datos</a></aside>
    <section className="dashboard-main"><div className="dash-heading"><div><p className="eyebrow">{new Intl.DateTimeFormat("es-EC", { weekday: "long", day: "numeric", month: "long" }).format(new Date())}</p><h1>{pantalla === "turnos" ? sesion.rol === "cliente" ? "Tu visita" : "Tu equipo" : pantalla === "avisos" ? "Tus avisos" : pantalla === "clientes" ? "Personas que vuelven" : pantalla === "horarios" ? "Tu disponibilidad" : "El ritmo del negocio"}</h1><p>{pantalla === "turnos" ? "Aquí tienes el avance de tus turnos." : "Información clara para organizar cada jornada."}</p></div><button className="button button-small" onClick={() => { setPantalla("turnos"); setMostrarAlta(true); }}>+ Solicitar turno</button></div>
      {pantalla === "turnos" ? <Turnos sesion={sesion} refresh={revision} setAviso={setAviso} mostrarAlta={mostrarAlta} setMostrarAlta={cambiarAlta} /> : pantalla === "avisos" ? <BandejaAvisos avisos={avisos} /> : pantalla === "clientes" ? <Clientes refresh={revision} /> : pantalla === "horarios" ? <Horarios profesionales={revision} /> : <Reportes />}
    </section></main>;
}

function BandejaAvisos({ avisos }: { avisos: AvisoRecibido[] }) {
  return <section className="panel-card"><h2>Avisos recibidos</h2><p className="small-muted">Aquí se guardan en este navegador hasta 100 avisos recibidos mientras mantienes abierto tu panel. Los avisos anteriores, recibidos con el panel cerrado o en otro dispositivo no aparecen.</p>{avisos.length === 0 ? <EmptyState titulo="Todavía no tienes avisos" detalle="Los cambios nuevos aparecerán aquí." /> : avisos.map((aviso, indice) => <div className="report-row" key={`${aviso.recibidoEn}-${indice}`}><span>{aviso.tipo === "estado_cambiado" ? `Turno #${aviso.id}: ${nombreEstado[aviso.estado || ""] || aviso.estado || "estado actualizado"}` : aviso.tipo === "turno_nuevo" ? `Nuevo turno #${aviso.id}` : `Pago actualizado del turno #${aviso.id}`}<br /><small>{new Date(aviso.recibidoEn).toLocaleString("es-EC")}</small></span></div>)}</section>;
}

function Turnos({ sesion, refresh, setAviso, mostrarAlta, setMostrarAlta }: { sesion: Usuario; refresh: number; setAviso: (s: string) => void; mostrarAlta: boolean; setMostrarAlta: (abierto: boolean) => void }) {
  const [turnos, setTurnos] = useState<EstadoCarga<Turno[]>>({ estado: "cargando" });
  const [profesionales, setProfesionales] = useState<Profesional[]>([]);
  const [servicios, setServicios] = useState<Servicio[]>([]);
  const [edicion, setEdicion] = useState<Turno | null>(null);
  const [pago, setPago] = useState<Turno | null>(null);
  const [error, setError] = useState("");
  const [filtro, setFiltro] = useState<"todos" | "activos" | "finalizados">("todos");

  const cargar = useCallback(() => {
    setTurnos({ estado: "cargando" });
    api<Turno[]>("/turnos").then((datos) => setTurnos({ estado: "listo", datos })).catch((e: Error) => setTurnos({ estado: "error", mensaje: e.message }));
  }, []);
  useEffect(() => { cargar(); api<Profesional[]>("/profesionales").then(setProfesionales).catch(() => undefined); api<Servicio[]>("/servicios").then(setServicios).catch(() => undefined); }, [cargar]);
  useEffect(() => { if (refresh) cargar(); }, [refresh, cargar]);

  async function cambiar(id: number, estado: string) {
    setError("");
    try { await api<Turno>(`/turnos/${id}`, { method: "PATCH", body: JSON.stringify({ estado }) }); cargar(); setAviso("El turno se actualizó."); }
    catch (e) { setError(e instanceof Error ? e.message : "No pudimos actualizar el turno."); }
  }
  async function borrar(id: number) {
    setError("");
    try { await api(`/turnos/${id}`, { method: "DELETE" }); cargar(); setAviso("La solicitud se retiró."); }
    catch (e) { setError(e instanceof Error ? e.message : "No pudimos retirar la solicitud."); }
  }
  async function crear(data: { profesional_id: number; servicio_codigo: string; servicio: string; cliente: string; canal: string }) {
    setError("");
    try {
      await api<Turno>("/turnos", { method: "POST", body: JSON.stringify({ ...data, cliente: data.cliente || sesion.usuario, canal: data.canal || "app" }) });
      setMostrarAlta(false); cargar(); setAviso("Tu solicitud ya está en la cola.");
    } catch (e) { setError(e instanceof Error ? e.message : "No pudimos guardar tu solicitud."); }
  }
  async function guardarEdicion(id: number, cliente: string, servicio: string) {
    try { await api<Turno>(`/turnos/${id}`, { method: "PUT", body: JSON.stringify({ cliente, servicio }) }); setEdicion(null); cargar(); setAviso("Los datos del turno se actualizaron."); }
    catch (e) { setError(e instanceof Error ? e.message : "No pudimos actualizar los datos."); }
  }

  return <>
    <div className="turnos-toolbar"><div className="filter-tabs">{(["todos", "activos", "finalizados"] as const).map((f) => <button key={f} className={filtro === f ? "filter-active" : ""} onClick={() => setFiltro(f)}>{f === "todos" ? "Todos" : f === "activos" ? "Activos" : "Finalizados"}</button>)}</div><span className="count-note">{turnos.estado === "listo" ? `${turnos.datos.length} turnos` : ""}</span></div>
    {error && <FriendlyError texto={error} />}
    {turnos.estado === "cargando" ? <LoadingCard texto="Cargando turnos…" /> : turnos.estado === "error" ? <RetryState texto={turnos.mensaje} onRetry={cargar} /> : turnos.datos.length === 0 ? <EmptyState titulo="Todavía no hay turnos" detalle="Cuando haya una solicitud, aparecerá aquí." action={sesion.rol === "cliente" ? <button className="button button-small" onClick={() => setMostrarAlta(true)}>Solicitar un turno</button> : undefined} /> :
      <div className="turn-list">{turnos.datos.filter((t) => filtro === "todos" || (filtro === "activos" ? !["finalizado", "pagado", "cancelado"].includes(t.estado) : ["finalizado", "pagado", "cancelado"].includes(t.estado))).map((t) => <article className="turn-card" key={t.id}><div className="turn-date"><strong>{new Date(t.hora_solicitud).toLocaleDateString("es-EC", { day: "2-digit" })}</strong><span>{new Date(t.hora_solicitud).toLocaleDateString("es-EC", { month: "short" })}</span></div><div className="turn-info"><div className="turn-title"><h3>{nombreVisible(t.servicio)}</h3><span className={`status status-${t.estado}`}>{nombreEstado[t.estado] || t.estado}</span></div><p>{sesion.rol === "profesional" ? t.cliente : `Profesional #${t.profesional_id}`} · {new Date(t.hora_solicitud).toLocaleTimeString("es-EC", { hour: "2-digit", minute: "2-digit" })}</p><div className="turn-progress"><span className={t.estado !== "solicitado" ? "done" : ""} /><span className={["avisado", "en_atencion", "finalizado", "pagado"].includes(t.estado) ? "done" : ""} /><span className={["en_atencion", "finalizado", "pagado"].includes(t.estado) ? "done" : ""} /><span className={["finalizado", "pagado"].includes(t.estado) ? "done" : ""} /></div>
          <div className="turn-actions">{pagosHabilitados && sesion.rol === "cliente" && (t.estado === "finalizado" || t.estado === "pagado") && <button className="action-link" onClick={() => setPago(t)}>{t.estado === "pagado" ? "Ver comprobante" : "Consultar pago"}</button>}{sesion.rol === "profesional" && nextStates[t.estado]?.map((estado) => <button key={estado} className="action-link" onClick={() => cambiar(t.id, estado)}>{statusAction[estado]}</button>)}{sesion.rol === "cliente" && ["solicitado", "en_cola", "avisado"].includes(t.estado) && <button className="action-link" onClick={() => setEdicion(t)}>Editar</button>}{sesion.rol === "cliente" && ["solicitado", "cancelado"].includes(t.estado) && <button className="action-link danger-link" onClick={() => borrar(t.id)}>Retirar</button>}</div>
        </div><div className="turn-more">•••</div></article>)}</div>}
    {mostrarAlta && <Modal title={sesion.rol === "profesional" ? "Registrar visita" : "Solicitar un turno"} close={() => setMostrarAlta(false)}><NuevaSolicitud rol={sesion.rol} profesionales={profesionales} servicios={servicios} onSave={crear} /></Modal>}
    {pago && <Modal title="Pago del turno" cerrarConFondo={false} close={() => setPago(null)}><FormularioPago key={pago.id} turnoId={pago.id} usuarioId={sesion.id} revision={refresh} actualizarTurnos={cargar} /></Modal>}
    {edicion && <Modal title="Editar solicitud" close={() => setEdicion(null)}><EditarTurno turno={edicion} onSave={guardarEdicion} /></Modal>}
  </>;
}

const nextStates: Record<string, string[]> = { solicitado: ["en_cola", "cancelado"], en_cola: ["avisado", "cancelado"], avisado: ["en_atencion", "cancelado"], en_atencion: ["finalizado"] };
const statusAction: Record<string, string> = { en_cola: "Aceptar turno", avisado: "Avisar al cliente", en_atencion: "Iniciar atención", finalizado: "Finalizar servicio", cancelado: "Cancelar" };

function NuevaSolicitud({ rol, profesionales, servicios, onSave }: { rol: Usuario["rol"]; profesionales: Profesional[]; servicios: Servicio[]; onSave: (data: { profesional_id: number; servicio_codigo: string; servicio: string; cliente: string; canal: string }) => void }) {
  const [profesional, setProfesional] = useState("");
  const [servicio, setServicio] = useState("");
  const [cliente, setCliente] = useState("");
  const [canal, setCanal] = useState(rol === "profesional" ? "presencial" : "app");
  const [frase, setFrase] = useState("");
  const [estado, setEstado] = useState("");
  const [cargando, setCargando] = useState(false);
  const [sugerencia, setSugerencia] = useState("");
  const elegidos = servicios.find((s) => s.codigo === servicio);
  async function sugerir(e: FormEvent) {
    e.preventDefault(); setEstado(""); setCargando(true);
    try {
      const data = await api<{ profesional_id: number | null; servicio_codigo: string | null }>("/turnos/interpretar", { method: "POST", body: JSON.stringify({ texto: frase }) });
      if (data.profesional_id) setProfesional(String(data.profesional_id));
      if (data.servicio_codigo) setServicio(data.servicio_codigo);
      setSugerencia("Revisa la selección y confirma tu solicitud.");
    } catch (e) { setEstado(e instanceof Error ? e.message : "No pudimos generar una sugerencia. Puedes elegir manualmente."); }
    finally { setCargando(false); }
  }
  return <form className="form-stack" onSubmit={(e) => { e.preventDefault(); const elegido = servicios.find((s) => s.codigo === servicio); if (elegido) onSave({ profesional_id: Number(profesional), servicio_codigo: elegido.codigo, servicio: elegido.nombre, cliente, canal }); }}>
    {rol === "cliente" && <div className="ai-box"><div className="ai-top"><span>✧</span><div><strong>Cuéntanos qué buscas</strong><small>Una sugerencia para empezar. Tú decides.</small></div></div><div className="ai-row"><input value={frase} maxLength={300} onChange={(e) => setFrase(e.target.value)} placeholder="Ej. Un corte clásico y arreglo de barba" aria-label="Describe el servicio que buscas"/><button type="button" className="button button-small" disabled={cargando || !frase.trim()} onClick={sugerir}>{cargando ? "Pensando…" : "Sugerir"}</button></div>{sugerencia && <p className="success-text">{sugerencia}</p>}{estado && <p className="friendly-error">{estado}</p>}<small>También puedes elegir todo manualmente.</small></div>}
    {rol === "profesional" && <><label>Nombre de la persona<input required value={cliente} onChange={(e) => setCliente(e.target.value)} placeholder="Nombre para la visita" /></label><label>Canal<select value={canal} onChange={(e) => setCanal(e.target.value)}><option value="presencial">Presencial</option><option value="app">Aplicación</option></select></label></>}
    <label>Profesional<select required value={profesional} onChange={(e) => setProfesional(e.target.value)}><option value="">Selecciona una persona</option>{profesionales.map((p) => <option key={p.id} value={p.id}>{nombreVisible(p.nombre)} · {p.especialidades}</option>)}</select></label>
    <label>Servicio<select required value={servicio} onChange={(e) => setServicio(e.target.value)}><option value="">Selecciona un servicio</option>{servicios.map((s) => <option key={s.codigo} value={s.codigo}>{nombreVisible(s.nombre)}</option>)}</select></label>
    {elegidos && <div className="price-row"><span>Total del servicio</span><strong>${(elegidos.monto_centavos / 100).toFixed(2)} USD</strong></div>}
    <p className="small-muted">El turno se solicita ahora. No se reserva una hora específica; el equipo te avisará cuando sea tu momento.</p>
    <button className="button button-wide" disabled={!profesional || !servicio}>Enviar solicitud <span>↗</span></button>
  </form>;
}

function EditarTurno({ turno, onSave }: { turno: Turno; onSave: (id: number, cliente: string, servicio: string) => void }) {
  const [cliente, setCliente] = useState(turno.cliente);
  const [servicio, setServicio] = useState(turno.servicio);
  return <form className="form-stack" onSubmit={(e) => { e.preventDefault(); onSave(turno.id, cliente, servicio); }}><label>Nombre<input required value={cliente} onChange={(e) => setCliente(e.target.value)} /></label><label>Servicio<input required value={servicio} onChange={(e) => setServicio(e.target.value)} /></label><button className="button button-wide">Guardar cambios</button></form>;
}

function Clientes({ refresh }: { refresh: number }) {
  const [data, setData] = useState<EstadoCarga<{ id: number; nombre: string; telefono?: string }[]>>({ estado: "cargando" });
  const cargar = useCallback(() => { setData({ estado: "cargando" }); api<{ id: number; nombre: string; telefono?: string }[]>("/clientes").then((datos) => setData({ estado: "listo", datos })).catch((e: Error) => setData({ estado: "error", mensaje: e.message })); }, []);
  useEffect(() => { cargar(); }, [cargar, refresh]);
  return data.estado === "cargando" ? <LoadingCard texto="Cargando clientes…" /> : data.estado === "error" ? <RetryState texto={data.mensaje} onRetry={cargar} /> : data.datos.length === 0 ? <EmptyState titulo="Aún no hay clientes registrados" detalle="Cuando recibas solicitudes, podrás conocer a las personas que te visitan." /> : <div className="people-grid">{data.datos.map((c) => <article className="person-card" key={c.id}><div className="avatar">{c.nombre.slice(0, 1).toUpperCase()}</div><strong>{c.nombre}</strong><small>{c.telefono || "Cliente de Barbershift"}</small></article>)}</div>;
}

function Horarios({ profesionales }: { profesionales: number }) {
  const [lista, setLista] = useState<Profesional[]>([]);
  const [seleccion, setSeleccion] = useState("");
  const [horarios, setHorarios] = useState<EstadoCarga<{ dia_semana: number; inicio_minuto: number; fin_minuto: number }[]>>({ estado: "cargando" });
  useEffect(() => { api<Profesional[]>("/profesionales").then((data) => { setLista(data); if (data[0]) setSeleccion(String(data[0].id)); }).catch((e: Error) => setHorarios({ estado: "error", mensaje: e.message })); }, [profesionales]);
  const cargar = useCallback(() => { if (!seleccion) return; setHorarios({ estado: "cargando" }); api<{ dia_semana: number; inicio_minuto: number; fin_minuto: number }[]>(`/profesionales/${seleccion}/horarios`).then((datos) => setHorarios({ estado: "listo", datos })).catch((e: Error) => setHorarios({ estado: "error", mensaje: e.message })); }, [seleccion]);
  useEffect(() => { cargar(); }, [cargar]);
  return <section className="panel-card"><div className="panel-card-heading"><h2>Horarios del equipo</h2><label className="inline-select"><span>Profesional</span><select value={seleccion} onChange={(e) => setSeleccion(e.target.value)}>{lista.map((p) => <option value={p.id} key={p.id}>{nombreVisible(p.nombre)}</option>)}</select></label></div>{horarios.estado === "cargando" ? <LoadingCard texto="Cargando horarios…" /> : horarios.estado === "error" ? <RetryState texto={horarios.mensaje} onRetry={cargar} /> : horarios.datos.length === 0 ? <EmptyState titulo="No hay franjas publicadas" detalle="Añade los horarios del profesional para que el equipo pueda organizarse." /> : <div className="hours-list">{horarios.datos.map((h, i) => <div key={`${h.dia_semana}-${i}`}><strong>{["Domingo", "Lunes", "Martes", "Miércoles", "Jueves", "Viernes", "Sábado"][h.dia_semana]}</strong><span>{hora(h.inicio_minuto)} — {hora(h.fin_minuto)}</span></div>)}</div>}</section>;
}

function hora(minutos: number) { return `${String(Math.floor(minutos / 60)).padStart(2, "0")}:${String(minutos % 60).padStart(2, "0")}`; }

type Resumen = {
  turnosPorEstado: { estado: string; cantidad: number }[];
  turnosPorFecha: { fecha: string; cantidad: number }[];
};
type Periodo = { desde: string; hasta: string };
type ResultadoGraphQL<T> = { data?: T; errors?: { message: string }[] };

const consultaEstados = `query TurnosPorEstado($desde: String!, $hasta: String!) {
  turnosPorEstado(desde: $desde, hasta: $hasta) { estado cantidad }
}`;
const consultaFechas = `query TurnosPorFecha($desde: String!, $hasta: String!) {
  turnosPorFecha(desde: $desde, hasta: $hasta) { fecha cantidad }
}`;

async function consultarReporte<T>(query: string, variables: Periodo, signal: AbortSignal): Promise<T> {
  const resultado = await api<ResultadoGraphQL<T>>("/graphql", {
    method: "POST", body: JSON.stringify({ query, variables }), signal,
  });
  if (resultado.errors?.length || !resultado.data) throw new Error("No pudimos cargar los reportes para este periodo.");
  return resultado.data;
}

function hoyEnEcuador(): string {
  const partes = new Intl.DateTimeFormat("es-EC", {
    timeZone: "America/Guayaquil", year: "numeric", month: "2-digit", day: "2-digit",
  }).formatToParts(new Date());
  return ["year", "month", "day"].map((tipo) => partes.find((p) => p.type === tipo)?.value).join("-");
}

function Reportes() {
  const [periodo, setPeriodo] = useState<Periodo>(() => {
    const hasta = hoyEnEcuador();
    return { desde: `${hasta.slice(0, 7)}-01`, hasta };
  });
  const [desde, setDesde] = useState(periodo.desde);
  const [hasta, setHasta] = useState(periodo.hasta);
  const [data, setData] = useState<EstadoCarga<Resumen>>({ estado: "cargando" });
  const [revision, setRevision] = useState(0);
  useEffect(() => {
    const control = new AbortController();
    setData({ estado: "cargando" });
    Promise.all([
      consultarReporte<Pick<Resumen, "turnosPorEstado">>(consultaEstados, periodo, control.signal),
      consultarReporte<Pick<Resumen, "turnosPorFecha">>(consultaFechas, periodo, control.signal),
    ]).then(([estados, fechas]) => {
      if (!control.signal.aborted) setData({ estado: "listo", datos: { ...estados, ...fechas } });
    }).catch((e: Error) => {
      if (!control.signal.aborted) setData({ estado: "error", mensaje: e.message });
    });
    return () => control.abort();
  }, [periodo, revision]);

  return <div className="report-area">
    <form className="date-filter" onSubmit={(e) => { e.preventDefault(); setPeriodo({ desde, hasta }); }}>
      <label>Desde<input type="date" required value={desde} max={hasta} onChange={(e) => setDesde(e.target.value)} /></label>
      <label>Hasta<input type="date" required value={hasta} min={desde} onChange={(e) => setHasta(e.target.value)} /></label>
      <button className="button button-small">Ver reporte</button>
    </form>
    {data.estado === "cargando" ? <LoadingCard texto="Preparando reportes…" /> :
      data.estado === "error" ? <RetryState texto={data.mensaje} onRetry={() => setRevision((n) => n + 1)} /> :
      <div className="report-grid">
        <section className="panel-card"><h2>Turnos por estado</h2>
          {data.datos.turnosPorEstado.length === 0 ? <EmptyState titulo="No hay turnos en este periodo" detalle="Prueba con otras fechas." /> :
            data.datos.turnosPorEstado.map((r) => <div className="report-row" key={r.estado}><span>{nombreEstado[r.estado] || r.estado}</span><strong>{r.cantidad}</strong></div>)}
        </section>
        <section className="panel-card"><h2>Turnos por fecha</h2>
          {data.datos.turnosPorFecha.length === 0 ? <EmptyState titulo="No hay turnos en este periodo" detalle="Prueba con otras fechas." /> :
            data.datos.turnosPorFecha.map((r) => <div className="report-row" key={r.fecha}>
              <span>{new Intl.DateTimeFormat("es-EC", { dateStyle: "medium", timeZone: "UTC" }).format(new Date(r.fecha))}</span>
              <strong>{r.cantidad}</strong>
            </div>)}
        </section>
      </div>}
  </div>;
}

function Privacidad() {
  return <main className="privacy-page wrap"><p className="eyebrow">BARBERSHIFT · TU PRIVACIDAD</p><h1>Una atención cercana<br /><em>también cuida tus datos.</em></h1><p className="privacy-intro">Usamos únicamente la información necesaria para gestionar tu experiencia en la barbería. Nunca solicitamos tu número de cédula.</p><div className="privacy-grid">
    <section><h2>Qué datos pedimos</h2><p>Tu nombre de usuario, el turno que solicitas y, si lo escribes, el nombre que usas durante la visita. No pedimos cédula. La tarjeta de demostración nunca es una tarjeta bancaria real.</p></section>
    <section><h2>Para qué los usamos</h2><p>Para crear y administrar turnos, mostrar el avance de la cola y atender consultas de privacidad.</p></section>
    <section><h2>Quién los ve</h2><p>El personal autorizado de la barbería puede ver la información necesaria para gestionar los turnos. Cada cliente consulta únicamente sus propios turnos.</p></section>
    <section><h2>Analítica</h2><p>Usamos Cloudflare Web Analytics para conocer visitas y rendimiento del sitio. Su medición se configura con el proveedor y no se emplea para identificarte dentro de Barbershift.</p></section>
    <section><h2>Inteligencia artificial</h2><p>Si pides una sugerencia, enviamos solo la frase que escribiste y el catálogo de profesionales y servicios a Google Gemini o Groq, según la configuración del servicio. La IA sugiere; tú confirmas.</p></section>
    <section><h2>Contacto</h2><p>En el registro puedes aceptar o rechazar una consulta breve sobre tu experiencia. Es opcional y no viene marcada. Puedes dejar de participar cuando quieras.</p></section>
  </div><p className="privacy-law">Tratamos tus datos de acuerdo con la Ley Orgánica de Protección de Datos Personales de Ecuador.</p></main>;
}

function Modal({ title, close, children, cerrarConFondo = true }: { title: string; close: () => void; children: ReactNode; cerrarConFondo?: boolean }) {
  useEffect(() => { const key = (e: KeyboardEvent) => { if (e.key === "Escape") close(); }; window.addEventListener("keydown", key); return () => window.removeEventListener("keydown", key); }, [close]);
  return <div className="modal-backdrop" role="presentation" onMouseDown={(e) => { if (cerrarConFondo && e.target === e.currentTarget) close(); }}><section className="modal" role="dialog" aria-modal="true" aria-labelledby="modal-title"><div className="modal-heading"><h2 id="modal-title">{title}</h2><button aria-label="Cerrar ventana" onClick={close}>×</button></div>{children}</section></div>;
}

function LoadingCard({ texto }: { texto: string }) { return <div className="state-card"><span className="loader"/><p>{texto}</p></div>; }
function FullState({ texto }: { texto: string }) { return <main className="full-state"><span className="loader"/><p>{texto}</p></main>; }
function FriendlyError({ texto }: { texto: string }) { return <div className="friendly-error" role="alert">{texto}</div>; }
function EmptyState({ titulo, detalle, action }: { titulo: string; detalle: string; action?: ReactNode }) { return <div className="state-card empty-state"><span className="empty-spark">✦</span><h3>{titulo}</h3><p>{detalle}</p>{action}</div>; }
function RetryState({ texto, onRetry }: { texto: string; onRetry: () => void }) { return <div className="state-card"><FriendlyError texto={texto} /><button className="button button-small" onClick={onRetry}>Intentar de nuevo</button></div>; }
