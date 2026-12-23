import type { DatesSetArg, EventClickArg } from "@fullcalendar/core";
import ruLocale from "@fullcalendar/core/locales/ru";
import dayGridPlugin from "@fullcalendar/daygrid";
import interactionPlugin, {
  type DateClickArg,
} from "@fullcalendar/interaction";
import listPlugin from "@fullcalendar/list";
import FullCalendar from "@fullcalendar/react";
import timeGridPlugin from "@fullcalendar/timegrid";
import { useNavigate } from "react-router";
import { useEffect, useRef, useState } from "react";
import {
  addDays,
  isoDate,
  isoTime,
  type ActionFilters,
} from "@/lib/actionBoard";
import { errorMessage } from "@/lib/api";
import { toCalendarItems } from "@/lib/calendarItems";
import { useActionCalendar } from "@/lib/queries";

type Props = { filters: ActionFilters; isCompact: boolean };

type Range = { from: string; to: string };

/** Week and month like Google Calendar; read-only — dates change in the editor */
export function ActionCalendar({ filters, isCompact }: Props) {
  const navigate = useNavigate();
  const [range, setRange] = useState<Range | null>(null);
  const boxRef = useRef<HTMLDivElement>(null);
  const calendarRef = useRef<FullCalendar>(null);

  // FullCalendar re-measures only on window resize; the split border resizes its box alone
  useEffect(() => {
    const box = boxRef.current;
    if (!box) return;
    const observer = new ResizeObserver(() =>
      calendarRef.current?.getApi().updateSize(),
    );
    observer.observe(box);
    return () => observer.disconnect();
  }, []);
  const calendar = useActionCalendar(range);
  const items = calendar.data ? toCalendarItems(calendar.data, filters) : [];

  const handleDatesSet = (arg: DatesSetArg) => {
    // FullCalendar's end is exclusive
    const next = {
      from: isoDate(arg.start),
      to: addDays(isoDate(arg.end), -1),
    };
    setRange((current) =>
      current?.from === next.from && current.to === next.to ? current : next,
    );
  };

  const handleClick = (arg: EventClickArg) => {
    const actionId: unknown = arg.event.extendedProps.actionId;
    if (typeof actionId === "number") navigate(`/actions/${actionId}`);
  };

  const handleDateClick = (arg: DateClickArg) => {
    const time = arg.allDay ? "" : `&time=${isoTime(arg.date)}`;
    navigate(`/actions/new?date=${isoDate(arg.date)}${time}`);
  };

  return (
    <div className="action-calendar flex h-full min-h-0 flex-col p-3 md:p-4">
      {calendar.error ? (
        <p className="mb-2 text-sm text-danger">
          {errorMessage(calendar.error)}
        </p>
      ) : null}
      <div ref={boxRef} className="min-h-0 flex-1">
        <FullCalendar
          ref={calendarRef}
          plugins={[
            dayGridPlugin,
            timeGridPlugin,
            listPlugin,
            interactionPlugin,
          ]}
          locale={ruLocale}
          firstDay={1}
          initialView={isCompact ? "listWeek" : "dayGridMonth"}
          headerToolbar={{
            left: "prev,next today",
            center: "title",
            right: isCompact
              ? "listWeek,timeGridDay,dayGridMonth"
              : "timeGridWeek,dayGridMonth,timeGridDay,listWeek",
          }}
          buttonText={{ listWeek: "Список" }}
          height="100%"
          nowIndicator
          scrollTime="08:00:00"
          slotLabelFormat={{
            hour: "2-digit",
            minute: "2-digit",
            hour12: false,
          }}
          eventTimeFormat={{
            hour: "2-digit",
            minute: "2-digit",
            hour12: false,
          }}
          dayMaxEvents
          editable={false}
          events={items}
          datesSet={handleDatesSet}
          eventClick={handleClick}
          dateClick={handleDateClick}
        />
      </div>
    </div>
  );
}
