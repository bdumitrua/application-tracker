type Props = { onClick: () => void };

/** "Убрать" next to a field label: clears the field and hides it */
export function FieldRemoveButton({ onClick }: Props) {
  return (
    <button
      type="button"
      className="text-xs text-fg-subtle hover:text-danger"
      onClick={onClick}
    >
      Убрать
    </button>
  );
}
