// SPDX-License-Identifier: MIT
import { api } from "../../api/client";
import type { components } from "../../api/schema.gen";
import type { FormAnswers } from "../../components";

type S = components["schemas"];

export type AutomationStatus = S["AutomationStatus"];
export type AutomationMode = S["AutomationMode"];
export type AutomationCall = S["AutomationCall"];
export type AutomationRequest = S["AutomationRequest"];
export type AutomationTester = S["AutomationTester"];
export type DeploymentForm = S["DeploymentForm"];
export type TestResult = S["DeploymentTestResult"];

const base = "/api/v1/admin/automation";

export const getAutomation = () => api.get<AutomationStatus>(base);
export const listRequests = () => api.get<S["AutomationRequestList"]>(`${base}/requests`);
export const setMode = (mode: AutomationMode) => api.put<S["AutomationModeBody"]>(`${base}/mode`, { mode });
export const addTester = (email: string) => api.post<AutomationTester>(`${base}/testers`, { email });
export const removeTester = (id: number) => api.delete<void>(`${base}/testers/${id}`);
export const getForm = () => api.get<DeploymentForm>(`${base}/form`);
export const saveForm = (form: DeploymentForm) => api.put<DeploymentForm>(`${base}/form`, form);
export const sendTestRequest = (answers: FormAnswers) => api.post<TestResult>(`${base}/test-request`, { answers });
/** An admin ends anyone's open request, with a reason the holder sees. */
export const endRequest = (id: number, reason: string) =>
  api.post<S["DeploymentRequest"]>(`/api/v1/deployment-requests/${id}/cancel`, { reason });
