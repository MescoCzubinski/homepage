export const RetryAlert = ({
  message,
  onRetry,
  className,
}: {
  message: string;
  onRetry: () => void;
  className?: string;
}) => (
  <div
    role="alert"
    className={`flex flex-col items-center gap-3 ${className ?? ""}`}
  >
    <p>{message}</p>
    <button
      type="button"
      onClick={onRetry}
      className="underline underline-offset-4"
    >
      Try again
    </button>
  </div>
);
