import { useNavigate } from "react-router-dom";

type AppTopBarProps = {
  title: string;
  subtitle?: string;
  fallbackTo?: string;
};

export function AppTopBar({ title, subtitle, fallbackTo = "/goals" }: AppTopBarProps) {
  const navigate = useNavigate();

  const onBack = () => {
    if (window.history.length > 1) {
      navigate(-1);
      return;
    }
    navigate(fallbackTo, { replace: true });
  };

  return (
    <header className="app-topbar-shell">
      <div className="app-topbar">
        <button aria-label="返回" className="page-back-btn" type="button" onClick={onBack}>
          <span aria-hidden="true" className="page-back-icon">
            ←
          </span>
        </button>
        <div className="page-header-copy">
          <p className="page-header-eyebrow">BOTOP</p>
          <strong>{title}</strong>
          {subtitle ? <span>{subtitle}</span> : null}
        </div>
      </div>
    </header>
  );
}
