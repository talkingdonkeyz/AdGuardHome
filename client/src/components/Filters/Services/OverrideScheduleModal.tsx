import React, { useState } from 'react';
import { useTranslation } from 'react-i18next';
import ReactModal from 'react-modal';

import { ScheduleForm } from './ScheduleForm';

export type Schedule = {
    time_zone: string;
    [day: string]: unknown;
};

interface OverrideScheduleModalProps {
    serviceId: string;
    serviceName?: string;
    globalSchedule: Schedule;
    existingOverride?: Schedule;
    overrideExists: boolean;
    onClose: () => void;
    onReset: () => void;
    onSave: (schedule: Schedule) => void;
}

export const OverrideScheduleModal = ({
    serviceId,
    serviceName,
    globalSchedule,
    existingOverride,
    overrideExists,
    onClose,
    onReset,
    onSave,
}: OverrideScheduleModalProps) => {
    const [t] = useTranslation();
    const [draftSchedule, setDraftSchedule] = useState<Schedule>(existingOverride ?? globalSchedule);
    const displayName = serviceName || serviceId;

    return (
        <ReactModal
            className="Modal__Bootstrap modal-dialog modal-dialog-centered modal-dialog--schedule"
            closeTimeoutMS={0}
            isOpen={true}
            onRequestClose={onClose}>
            <div className="modal-content">
                <div className="modal-header">
                    <h4 className="modal-title">
                        {t('schedule_edit_for', {
                            service: displayName,
                            defaultValue: `Edit ${displayName} schedule`,
                        })}
                    </h4>
                    <button type="button" className="close" onClick={onClose}>
                        <span className="sr-only">Close</span>
                    </button>
                </div>

                <div className="modal-body">
                    <ScheduleForm
                        schedule={draftSchedule}
                        onScheduleSubmit={setDraftSchedule}
                        clientForm
                    />
                </div>

                <div className="modal-footer">
                    <div className="btn-list">
                        {overrideExists && (
                            <button
                                type="button"
                                className="btn btn-outline-secondary btn-standard"
                                onClick={onReset}>
                                {t('schedule_use_global', { defaultValue: 'Use global schedule' })}
                            </button>
                        )}
                        <button
                            type="button"
                            className="btn btn-success btn-standard"
                            onClick={() => onSave(draftSchedule)}>
                            {t('schedule_save')}
                        </button>
                    </div>
                </div>
            </div>
        </ReactModal>
    );
};
