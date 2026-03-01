import { useEffect, useState } from "react";
import type { FormEvent } from "react";
import { useLLMSettings, useSaveLLMSettings, useSystemPreset, useTestLLMSettings } from "@/features/goals/hooks/useSettings";
import type { LLMSettings } from "@/features/goals/types/settings";

const emptySettings: LLMSettings = {
  provider: "openai",
  model: "",
  apiKey: "",
  baseUrl: "https://api.openai.com/v1",
  temperature: 0.3,
  topP: 1,
  maxTokens: 4096,
  systemPrompt: ""
};

export function SettingsPage() {
  const settingsQuery = useLLMSettings();
  const saveMutation = useSaveLLMSettings();
  const testMutation = useTestLLMSettings();
  const systemPresetMutation = useSystemPreset();
  const [form, setForm] = useState<LLMSettings>(emptySettings);
  const [testStatus, setTestStatus] = useState<string>("");
  const [saveStatus, setSaveStatus] = useState<string>("");
  const [presetStatus, setPresetStatus] = useState<string>("");

  useEffect(() => {
    if (settingsQuery.data) {
      setForm(settingsQuery.data);
    }
  }, [settingsQuery.data]);

  const save = async (e: FormEvent) => {
    e.preventDefault();
    setSaveStatus("");
    try {
      await saveMutation.mutateAsync(form);
      setSaveStatus("保存成功");
      setForm((prev) => ({ ...prev, apiKey: "", apiKeyConfigured: true }));
    } catch (err) {
      const msg = err instanceof Error ? err.message : "unknown";
      if (msg.includes("Failed to fetch")) {
        setSaveStatus("保存失败：后端未启动或接口地址不可达");
      } else {
        setSaveStatus("保存失败：请检查参数或服务端返回");
      }
    }
  };

  const testConnection = async () => {
    setTestStatus("");
    try {
      await testMutation.mutateAsync(form);
      setTestStatus("连接成功");
    } catch (err) {
      const msg = err instanceof Error ? err.message : "unknown";
      if (msg.includes("Failed to fetch")) {
        setTestStatus("连接失败：后端未启动或接口地址不可达");
      } else {
        setTestStatus(`连接失败：${msg}`);
      }
    }
  };

  const readSystemPreset = async () => {
    setPresetStatus("");
    try {
      const preset = await systemPresetMutation.mutateAsync("openai");
      setForm((prev) => ({
        ...prev,
        ...preset,
        provider: "openai"
      }));
      setPresetStatus("已读取系统预设值");
    } catch (err) {
      const msg = err instanceof Error ? err.message : "unknown";
      if (msg.includes("Failed to fetch")) {
        setPresetStatus("读取失败：后端未启动或接口地址不可达");
      } else {
        setPresetStatus("读取失败：未找到可用的 OpenAI 系统预设值");
      }
    }
  };

  return (
    <main className="layout layout-wide">
      <section className="hero">
        <p className="hero-badge">BOTOP · 模型配置</p>
        <h1>配置测评生成模型</h1>
        <p>支持 OpenAI/Anthropic。保存后，基线测评将按该配置调用 LLM 生成完整题集。</p>
      </section>

      <section className="card">
        <div className="card-header">
          <h2>LLM 参数</h2>
          <p>请确保 API Key 与 Base URL 可用</p>
        </div>

        <form className="grid grid-two" onSubmit={save}>
          <label>
            Provider
            <select value={form.provider} onChange={(e) => setForm((p) => ({ ...p, provider: e.target.value as LLMSettings["provider"] }))}>
              <option value="openai">OpenAI</option>
              <option value="anthropic">Anthropic</option>
            </select>
          </label>

          <label>
            Model
            <input value={form.model} onChange={(e) => setForm((p) => ({ ...p, model: e.target.value }))} />
          </label>

          <label className="full-row">
            API Key
            <input
              type="password"
              value={form.apiKey}
              placeholder={form.apiKeyConfigured ? "已保存，留空表示继续使用当前密钥" : "请输入 API Key"}
              onChange={(e) => setForm((p) => ({ ...p, apiKey: e.target.value }))}
            />
          </label>

          <label className="full-row">
            Base URL
            <input value={form.baseUrl} onChange={(e) => setForm((p) => ({ ...p, baseUrl: e.target.value }))} />
          </label>

          <label>
            Temperature
            <input type="number" step="0.1" min={0} max={2} value={form.temperature} onChange={(e) => setForm((p) => ({ ...p, temperature: Number(e.target.value) }))} />
          </label>

          <label>
            Top P
            <input type="number" step="0.1" min={0.1} max={1} value={form.topP} onChange={(e) => setForm((p) => ({ ...p, topP: Number(e.target.value) }))} />
          </label>

          <label>
            Max Tokens
            <input type="number" min={256} value={form.maxTokens} onChange={(e) => setForm((p) => ({ ...p, maxTokens: Number(e.target.value) }))} />
          </label>

          <label className="full-row">
            System Prompt
            <textarea value={form.systemPrompt} onChange={(e) => setForm((p) => ({ ...p, systemPrompt: e.target.value }))} />
          </label>

          <div className="full-row action-row">
            <button className="primary-btn" type="submit" disabled={saveMutation.isPending}>
              {saveMutation.isPending ? "保存中..." : "保存配置"}
            </button>
            <button className="secondary-btn" type="button" onClick={testConnection} disabled={testMutation.isPending}>
              {testMutation.isPending ? "测试中..." : "测试连接"}
            </button>
            {form.provider === "openai" && (
              <button className="secondary-btn" type="button" onClick={readSystemPreset} disabled={systemPresetMutation.isPending}>
                {systemPresetMutation.isPending ? "读取中..." : "读取系统预设值"}
              </button>
            )}
          </div>
        </form>

        {settingsQuery.isError && <p className="error-text">加载设置失败：后端未启动或接口地址不可达</p>}
        {form.apiKeyConfigured && !form.apiKey && <p className="muted">当前已存在已保存的 API Key；如需替换，请输入新的密钥后保存。</p>}
        {presetStatus && <p className={presetStatus.includes("已读取") ? "success-text" : "error-text"}>{presetStatus}</p>}
        {saveStatus && <p className={saveStatus.includes("成功") ? "success-text" : "error-text"}>{saveStatus}</p>}
        {testStatus && <p className={testStatus.includes("成功") ? "success-text" : "error-text"}>{testStatus}</p>}
      </section>
    </main>
  );
}
