import type { ComponentProps } from "react";

type ButtonVariant = "primary" | "secondary" | "ghost" | "danger";
type ButtonSize = "sm" | "md" | "lg";

interface ButtonProps extends ComponentProps<"button"> {
  variant?: ButtonVariant;
  size?: ButtonSize;
}

const variants: Record<ButtonVariant, string> = {
  primary:
    "border-primary bg-primary text-primary-foreground hover:bg-primary-hover",
  secondary: "border-border bg-surface text-foreground hover:bg-surface-hover",
  ghost:
    "border-transparent bg-transparent text-foreground hover:bg-surface-hover",
  danger: "border-danger text-danger hover:bg-danger/10",
};

const sizes: Record<ButtonSize, string> = {
  sm: "min-h-10 px-3 text-sm",
  md: "min-h-11 px-4 text-sm",
  lg: "min-h-12 px-5 text-base",
};

export function Button({
  variant = "primary",
  size = "md",
  type = "button",
  className = "",
  children,
  ...props
}: ButtonProps) {
  const base =
    "inline-flex min-w-11 items-center justify-center gap-2 rounded-lg border font-medium transition-colors disabled:opacity-50";
  const classes = `${base} ${variants[variant]} ${sizes[size]} ${className}`;

  return (
    <button {...props} type={type} className={classes}>
      {children}
    </button>
  );
}
