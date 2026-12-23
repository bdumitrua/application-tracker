import type { ComponentType } from "react";
import { useParams } from "react-router";
import { parseRecordId } from "@/lib/recordId";
import { NotFoundScreen } from "@/views/NotFoundScreen";

type Props = { screen: ComponentType<{ id: number }> };

/** A page of one record: its id comes from the path, a malformed one is a missing page */
export function RecordPage({ screen: Screen }: Props) {
  const id = parseRecordId(useParams().id);
  // another record starts from a clean screen
  return id === null ? <NotFoundScreen /> : <Screen key={id} id={id} />;
}
