import { MailRegular } from "@fluentui/react-icons";
import { useI18n } from "../../lib/i18n";
import { Switch } from "../ui/Switch";
import { CardDecor, CardIcon, CardTitle } from "./Cards";

export function SMSDestinationCard({ enabled, loading, saving, onToggle }: {
  enabled: boolean;
  loading: boolean;
  saving: boolean;
  onToggle: (enabled: boolean) => void;
}) {
  const { t } = useI18n();
  return (
    <div className="ui-card group relative overflow-hidden p-8">
      <CardDecor />
      <div className="relative z-10 mb-6 flex items-center justify-between gap-4">
        <div className="flex items-center gap-3">
          <CardIcon><MailRegular className="text-[24px]" /></CardIcon>
          <CardTitle
            title={t("允许向 +86 发送短信")}
            subtitle={t("保存后立即生效，重启后保留")}
          />
        </div>
        <Switch checked={enabled} disabled={loading || saving} loading={saving}
          ariaLabel={t("允许向 +86 发送短信")} onChange={onToggle} />
      </div>
      <p className="relative z-10 text-xs leading-5 text-gray-500 dark:text-gray-400">
        {t("默认关闭。开启后允许通过 WiFi Calling 或蜂窝网络向 +86 号码提交短信；关闭后恢复拦截。适用于网页、Telegram、MCP 和自动任务，实际送达取决于运营商。")}
      </p>
    </div>
  );
}
