import React, { useState, useEffect } from 'react';
import { useTranslation } from 'react-i18next';

import ReactModal from 'react-modal';

import { Timezone } from './Timezone';

import { TimeSelect } from './TimeSelect';

import { TimePeriod } from './TimePeriod';
import { getFullDayName, getShortDayName, normalizeDay, Range } from './helpers';
import { LOCAL_TIMEZONE_VALUE } from '../../../../helpers/constants';

export const DAYS_OF_WEEK = ['sun', 'mon', 'tue', 'wed', 'thu', 'fri', 'sat'];

const INITIAL_START_TIME_MS = 0;
const INITIAL_END_TIME_MS = 86340000;

interface ModalProps {
    schedule: {
        time_zone: string;
        [day: string]: any;
    };
    currentDay?: string;
    isOpen: boolean;
    onClose: (...args: unknown[]) => unknown;
    onSubmit: (values: any) => void;
}

const rangesOverlap = (rs: Range[]): boolean => {
    const sorted = [...rs].sort((a, b) => a.start - b.start);
    for (let i = 1; i < sorted.length; i += 1) {
        if (sorted[i - 1].end > sorted[i].start) {
            return true;
        }
    }
    return false;
};

export const Modal = ({ isOpen, currentDay, schedule, onClose, onSubmit }: ModalProps) => {
    const [t] = useTranslation();

    const intialTimezone =
        schedule.time_zone === LOCAL_TIMEZONE_VALUE
            ? Intl.DateTimeFormat().resolvedOptions().timeZone
            : schedule.time_zone;

    const [timezone, setTimezone] = useState(intialTimezone);
    const [days, setDays] = useState<Set<string>>(new Set());
    const [ranges, setRanges] = useState<Range[]>([
        { start: INITIAL_START_TIME_MS, end: INITIAL_END_TIME_MS },
    ]);

    useEffect(() => {
        if (currentDay) {
            setDays(new Set([currentDay]));
            const existing = normalizeDay(schedule[currentDay]);
            if (existing.length > 0) {
                setRanges(existing.map((r) => ({ start: r.start, end: r.end })));
            }
        }
    }, [currentDay]);

    const hasInvalidRange = ranges.some((r) => r.start >= r.end);
    const hasOverlap = !hasInvalidRange && rangesOverlap(ranges);
    const wrongPeriod = hasInvalidRange || hasOverlap;

    const addDays = (day: any) => {
        const newDays = new Set(days);

        if (newDays.has(day)) {
            newDays.delete(day);
        } else {
            newDays.add(day);
        }

        setDays(newDays);
    };

    const activeDay = (day: any) => {
        return days.has(day);
    };

    const updateRange = (i: number, patch: Partial<Range>) => {
        setRanges((prev) => prev.map((r, idx) => (idx === i ? { ...r, ...patch } : r)));
    };

    const addRange = () => {
        setRanges((prev) => [...prev, { start: INITIAL_START_TIME_MS, end: INITIAL_END_TIME_MS }]);
    };

    const removeRange = (i: number) => {
        setRanges((prev) => (prev.length > 1 ? prev.filter((_, idx) => idx !== i) : prev));
    };

    const onFormSubmit = (e: any) => {
        e.preventDefault();

        const newSchedule = { ...schedule };

        const sortedRanges = [...ranges].sort((a, b) => a.start - b.start);

        Array.from(days).forEach((day) => {
            newSchedule[day] = sortedRanges;
        });

        if (timezone !== intialTimezone) {
            newSchedule.time_zone = timezone;
        }

        onSubmit(newSchedule);
    };

    return (
        <ReactModal
            className="Modal__Bootstrap modal-dialog modal-dialog-centered modal-dialog--schedule"
            closeTimeoutMS={0}
            isOpen={isOpen}
            onRequestClose={onClose}>
            <div className="modal-content">
                <div className="modal-header">
                    <h4 className="modal-title">{currentDay ? t('schedule_edit') : t('schedule_new')}</h4>

                    <button type="button" className="close" onClick={onClose}>
                        <span className="sr-only">Close</span>
                    </button>
                </div>

                <form onSubmit={onFormSubmit}>
                    <div className="modal-body">
                        <Timezone timezone={timezone} setTimezone={setTimezone} />

                        <div className="schedule__days">
                            {DAYS_OF_WEEK.map((day) => (
                                <button
                                    type="button"
                                    key={day}
                                    className="btn schedule__button-day"
                                    data-active={activeDay(day)}
                                    onClick={() => addDays(day)}>
                                    {getShortDayName(t, day)}
                                </button>
                            ))}
                        </div>

                        <div className="schedule__time-wrap">
                            {ranges.map((range, i) => (
                                <div key={i} className="schedule__time-row">
                                    <TimeSelect value={range.start} onChange={(v) => updateRange(i, { start: v })} />

                                    <TimeSelect value={range.end} onChange={(v) => updateRange(i, { end: v })} />

                                    <button
                                        type="button"
                                        className="btn btn-icon btn-outline-secondary btn-sm schedule__button"
                                        title={t('delete_table_action')}
                                        disabled={ranges.length === 1}
                                        onClick={() => removeRange(i)}>
                                        <svg className="icons">
                                            <use xlinkHref="#delete" />
                                        </svg>
                                    </button>
                                </div>
                            ))}

                            <button
                                type="button"
                                className="btn btn-outline-success btn-sm"
                                onClick={addRange}>
                                + {t('schedule_add_range', { defaultValue: 'Add time range' })}
                            </button>

                            {hasInvalidRange && <div className="schedule__error">{t('schedule_invalid_select')}</div>}
                            {hasOverlap && (
                                <div className="schedule__error">
                                    {t('schedule_overlap', { defaultValue: 'Time ranges overlap' })}
                                </div>
                            )}
                        </div>

                        <div className="schedule__info">
                            <div className="schedule__info-title">{t('schedule_modal_time_off')}</div>

                            <div className="schedule__info-row">
                                <svg className="icons schedule__info-icon">
                                    <use xlinkHref="#calendar" />
                                </svg>
                                {days.size ? (
                                    Array.from(days)
                                        .map((day) => getFullDayName(t, day))
                                        .join(', ')
                                ) : (
                                    <span>—</span>
                                )}
                            </div>

                            {ranges.map((range, i) => (
                                <div key={i} className="schedule__info-row">
                                    <svg className="icons schedule__info-icon">
                                        <use xlinkHref="#watch" />
                                    </svg>
                                    {range.start >= range.end ? (
                                        <span>—</span>
                                    ) : (
                                        <TimePeriod startTimeMs={range.start} endTimeMs={range.end} />
                                    )}
                                </div>
                            ))}
                        </div>

                        <div className="schedule__notice">{t('schedule_modal_description')}</div>
                    </div>

                    <div className="modal-footer">
                        <div className="btn-list">
                            <button
                                type="button"
                                className="btn btn-success btn-standard"
                                disabled={days.size === 0 || wrongPeriod}
                                onClick={onFormSubmit}>
                                {currentDay ? t('schedule_save') : t('schedule_add')}
                            </button>
                        </div>
                    </div>
                </form>
            </div>
        </ReactModal>
    );
};
