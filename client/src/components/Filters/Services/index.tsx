import React, { useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';

import { useDispatch, useSelector } from 'react-redux';

import { Form } from './Form';

import Card from '../../ui/Card';
import { getBlockedServices, getAllBlockedServices, updateBlockedServices } from '../../../actions/services';

import PageTitle from '../../ui/PageTitle';

import { ScheduleForm } from './ScheduleForm';
import { OverrideScheduleModal } from './OverrideScheduleModal';
import type { Schedule } from './OverrideScheduleModal';
import { RootState } from '../../../initialState';

const getInitialDataForServices = (initial: any) =>
    initial
        ? initial.reduce(
              (acc: Record<string, boolean>, service: any) => {
                  acc[service] = true;
                  return acc;
              },
              {} as Record<string, boolean>,
          )
        : initial;

const Services = () => {
    const [t] = useTranslation();
    const dispatch = useDispatch();

    const services = useSelector((state: RootState) => state.services);

    const [overrideServiceId, setOverrideServiceId] = useState<string | null>(null);

    useEffect(() => {
        dispatch(getBlockedServices());
        dispatch(getAllBlockedServices());
    }, []);

    const handleSubmit = (values: any) => {
        if (!values || !values.blocked_services) {
            return;
        }

        const blocked_services = Object.keys(values.blocked_services).filter(
            (service) => values.blocked_services[service],
        );

        dispatch(
            updateBlockedServices({
                ids: blocked_services,
                schedule: services.list.schedule,
                overrides: services.list.overrides,
            }),
        );
    };

    const handleScheduleSubmit = (values: any) => {
        dispatch(
            updateBlockedServices({
                ids: services.list.ids,
                schedule: values,
                overrides: services.list.overrides,
            }),
        );
    };

    const openOverride = (serviceId: string) => {
        setOverrideServiceId(serviceId);
    };

    const closeOverride = () => {
        setOverrideServiceId(null);
    };

    const saveOverride = (schedule: Schedule) => {
        if (overrideServiceId == null) {
            return;
        }
        const nextOverrides: Record<string, Schedule> = { ...(services.list.overrides || {}) };
        nextOverrides[overrideServiceId] = schedule;

        dispatch(
            updateBlockedServices({
                ids: services.list.ids,
                schedule: services.list.schedule,
                overrides: nextOverrides,
            }),
        );
        closeOverride();
    };

    const resetOverride = () => {
        if (overrideServiceId == null) {
            return;
        }
        const nextOverrides: Record<string, Schedule> = { ...(services.list.overrides || {}) };
        delete nextOverrides[overrideServiceId];

        dispatch(
            updateBlockedServices({
                ids: services.list.ids,
                schedule: services.list.schedule,
                overrides: nextOverrides,
            }),
        );
        closeOverride();
    };

    const initialValues = getInitialDataForServices(services.list.ids);

    if (!initialValues) {
        return null;
    }

    const overrideService =
        overrideServiceId != null
            ? services.allServices?.find((s: any) => s.id === overrideServiceId)
            : undefined;
    const overrideExists =
        overrideServiceId != null && !!services.list.overrides?.[overrideServiceId];

    return (
        <>
            <PageTitle title={t('blocked_services')} subtitle={t('blocked_services_desc')} />

            <Card bodyType="card-body box-body--settings">
                <div className="form">
                    <Form
                        initialValues={initialValues}
                        blockedServices={services.allServices}
                        serviceGroups={services.allGroups}
                        processing={services.processing}
                        processingSet={services.processingSet}
                        overrides={services.list.overrides}
                        onEditServiceSchedule={openOverride}
                        onSubmit={handleSubmit}
                    />
                </div>
            </Card>

            <Card
                title={t('schedule_services')}
                subtitle={t('schedule_services_desc')}
                bodyType="card-body box-body--settings"
            >
                <ScheduleForm schedule={services.list.schedule} onScheduleSubmit={handleScheduleSubmit} />
            </Card>

            {overrideServiceId != null && (
                <OverrideScheduleModal
                    serviceId={overrideServiceId}
                    serviceName={overrideService?.name}
                    globalSchedule={services.list.schedule}
                    existingOverride={services.list.overrides?.[overrideServiceId]}
                    overrideExists={overrideExists}
                    onClose={closeOverride}
                    onReset={resetOverride}
                    onSave={saveOverride}
                />
            )}
        </>
    );
};

export default Services;
