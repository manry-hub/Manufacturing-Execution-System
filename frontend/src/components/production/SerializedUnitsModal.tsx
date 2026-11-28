import React, { useEffect, useState } from 'react';
import {
  X,
  Activity,
  Layers,
  FileCheck2,
  AlertTriangle,
  QrCode,
  Gauge,
  CheckCircle2,
  XCircle,
} from 'lucide-react';
import type { ProductionOrder, SerializedUnit } from '../../types/production.js';
import { api } from '../../services/api.js';

interface SerializedUnitsModalProps {
  order: ProductionOrder;
  onClose: () => void;
}

export const SerializedUnitsModal: React.FC<SerializedUnitsModalProps> = ({ order, onClose }) => {
  const [units, setUnits] = useState<SerializedUnit[]>([]);
  const [loading, setLoading] = useState<boolean>(true);
  const [error, setError] = useState<string | null>(null);
  const [selectedUnit, setSelectedUnit] = useState<SerializedUnit | null>(null);
  const [genealogyLoading, setGenealogyLoading] = useState<boolean>(false);

  useEffect(() => {
    let isMounted = true;
    async function fetchUnits() {
      try {
        setLoading(true);
        setError(null);
        const data = await api.getOrderSerializedUnits(order.id);
        if (isMounted) {
          setUnits(data);
          if (data.length > 0) {
            handleSelectUnit(data[0].serialNumber);
          }
        }
      } catch (err) {
        if (isMounted) {
          setError(err instanceof Error ? err.message : 'Failed to load serialized units');
        }
      } finally {
        if (isMounted) setLoading(false);
      }
    }
    void fetchUnits();
    return () => {
      isMounted = false;
    };
  }, [order.id]);

  async function handleSelectUnit(serialNumber: string) {
    try {
      setGenealogyLoading(true);
      const detailed = await api.getUnitGenealogy(serialNumber);
      setSelectedUnit(detailed);
    } catch {
      // Fallback to local unit object
      const fallback = units.find((u) => u.serialNumber === serialNumber) || null;
      setSelectedUnit(fallback);
    } finally {
      setGenealogyLoading(false);
    }
  }

  const getStatusBadge = (status: SerializedUnit['status']) => {
    switch (status) {
      case 'TEST_PASSED':
      case 'PDI_PASSED':
      case 'SHIPPED':
        return (
          <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded text-xs font-semibold bg-[#EFFFD6] text-[#216E4E] border border-[#6A9A23]">
            <CheckCircle2 className="h-3 w-3" />
            {status}
          </span>
        );
      case 'TEST_FAILED':
        return (
          <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded text-xs font-semibold bg-[#FFEBE6] text-[#BF2600] border border-[#FF8F73]">
            <XCircle className="h-3 w-3" />
            TEST FAILED
          </span>
        );
      case 'IN_FABRICATION':
      case 'WELDED':
      case 'PAINTED':
        return (
          <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded text-xs font-semibold bg-[#E9F2FE] text-[#123263] border border-[#357DE8]">
            <Activity className="h-3 w-3" />
            {status}
          </span>
        );
      default:
        return (
          <span className="inline-flex items-center gap-1 px-2 py-0.5 rounded text-xs font-medium bg-[#F1F2F4] text-[#505258] border border-[#DCDFE4]">
            {status}
          </span>
        );
    }
  };

  return (
    <div className="fixed inset-0 bg-[#0B120E66] backdrop-blur-xs flex items-center justify-center p-4 z-50">
      <div className="bg-[#FFFFFF] border border-[#0B120E24] rounded-lg shadow-xl w-full max-w-5xl max-h-[88vh] flex flex-col overflow-hidden animate-in fade-in-50 duration-200">
        {/* Header */}
        <div className="p-5 border-b border-[#0B120E24] flex items-center justify-between bg-[#F8F9FA]">
          <div className="flex items-center gap-3">
            <div className="p-2 rounded-md bg-[#E9F2FE] text-[#1868DB]">
              <QrCode className="h-5 w-5" />
            </div>
            <div>
              <div className="flex items-center gap-2">
                <h2 className="text-base font-bold text-[#292A2E]">
                  Serialized Units & As-Built Traveler
                </h2>
                <span className="px-2 py-0.5 rounded text-xs font-mono font-semibold bg-[#E9F2FE] text-[#1868DB] border border-[#357DE8]">
                  WO: {order.orderNumber}
                </span>
                {order.customerName && (
                  <span className="text-xs text-[#505258] font-medium">
                    Customer: {order.customerName}
                  </span>
                )}
              </div>
              <p className="text-xs text-[#505258] mt-0.5">
                Product: {order.product?.name ?? order.productId} &bull; Chassis:{' '}
                {order.chassisModel ?? 'N/A'}
              </p>
            </div>
          </div>
          <button
            type="button"
            onClick={onClose}
            aria-label="Close modal"
            className="p-1.5 rounded-md text-[#505258] hover:text-[#292A2E] hover:bg-[#F1F2F4] transition-colors"
          >
            <X className="h-5 w-5" />
          </button>
        </div>

        {/* Modal Body */}
        <div className="flex-1 overflow-y-auto flex flex-col md:flex-row divide-y md:divide-y-0 md:divide-x divide-[#0B120E24]">
          {/* Left Panel: Unit List */}
          <div className="w-full md:w-80 p-4 bg-[#F8F9FA] overflow-y-auto space-y-2">
            <div className="text-xs font-bold text-[#505258] uppercase tracking-wider mb-2 flex items-center justify-between">
              <span>Serialized Units ({units.length})</span>
              <span className="text-[10px] text-[#505258] font-normal">Select to inspect</span>
            </div>

            {loading ? (
              <div className="py-8 text-center text-xs text-[#505258]">Loading units...</div>
            ) : error ? (
              <div className="p-3 bg-[#FFEBE6] border border-[#FF8F73] rounded text-xs text-[#BF2600]">
                {error}
              </div>
            ) : units.length === 0 ? (
              <div className="py-8 text-center text-xs text-[#505258]">
                No serialized units registered for this order. Units will be assigned upon ERP release.
              </div>
            ) : (
              units.map((unit) => {
                const isSelected = selectedUnit?.serialNumber === unit.serialNumber;
                return (
                  <button
                    key={unit.id}
                    type="button"
                    onClick={() => handleSelectUnit(unit.serialNumber)}
                    className={`w-full text-left p-3 rounded-md border transition-all ${
                      isSelected
                        ? 'bg-[#FFFFFF] border-[#1868DB] shadow-xs'
                        : 'bg-[#FFFFFF] border-[#0B120E1A] hover:border-[#1868DB80]'
                    }`}
                  >
                    <div className="flex items-center justify-between">
                      <span className="font-mono text-xs font-bold text-[#292A2E]">
                        {unit.serialNumber}
                      </span>
                      {getStatusBadge(unit.status)}
                    </div>
                    {unit.heatNumber && (
                      <div className="text-[11px] text-[#505258] mt-1 font-mono">
                        Heat: {unit.heatNumber}
                      </div>
                    )}
                  </button>
                );
              })
            )}
          </div>

          {/* Right Panel: Unit Detail & Traveler */}
          <div className="flex-1 p-6 overflow-y-auto">
            {genealogyLoading ? (
              <div className="py-16 text-center text-xs text-[#505258]">
                Loading unit traveler & test certs...
              </div>
            ) : selectedUnit ? (
              <div className="space-y-6">
                {/* Unit Overview Card */}
                <div className="p-4 rounded-lg bg-[#F8F9FA] border border-[#0B120E24]">
                  <div className="flex flex-wrap items-center justify-between gap-2 border-b border-[#0B120E1A] pb-3 mb-3">
                    <div>
                      <span className="text-xs text-[#505258] font-medium">Physical Unit Serial</span>
                      <h3 className="text-lg font-bold font-mono text-[#292A2E]">
                        {selectedUnit.serialNumber}
                      </h3>
                    </div>
                    <div>{getStatusBadge(selectedUnit.status)}</div>
                  </div>

                  <div className="grid grid-cols-2 md:grid-cols-4 gap-4 text-xs">
                    <div>
                      <span className="text-[#505258] block">Steel Heat Number:</span>
                      <span className="font-mono font-semibold text-[#292A2E]">
                        {selectedUnit.heatNumber ?? 'N/A'}
                      </span>
                    </div>
                    <div>
                      <span className="text-[#505258] block">Material Spec:</span>
                      <span className="font-semibold text-[#292A2E]">
                        {selectedUnit.materialSpec ?? 'Domex 700 / Hardox 450'}
                      </span>
                    </div>
                    <div>
                      <span className="text-[#505258] block">Registered At:</span>
                      <span className="text-[#292A2E]">
                        {new Date(selectedUnit.createdAt).toLocaleDateString()}
                      </span>
                    </div>
                    <div>
                      <span className="text-[#505258] block">Last Status Update:</span>
                      <span className="text-[#292A2E]">
                        {new Date(selectedUnit.updatedAt).toLocaleTimeString()}
                      </span>
                    </div>
                  </div>
                </div>

                {/* Hydraulic Test Bench Certification Section */}
                <div>
                  <h4 className="text-xs font-bold text-[#292A2E] uppercase tracking-wider mb-2 flex items-center gap-1.5">
                    <Gauge className="h-4 w-4 text-[#1868DB]" />
                    <span>Hydraulic Proof & Leak Pressure Test Bench Records</span>
                  </h4>

                  {selectedUnit.hydraulicTests && selectedUnit.hydraulicTests.length > 0 ? (
                    <div className="space-y-3">
                      {selectedUnit.hydraulicTests.map((test) => (
                        <div
                          key={test.id}
                          className={`p-4 rounded-lg border ${
                            test.isPass
                              ? 'bg-[#EFFFD61A] border-[#6A9A23]'
                              : 'bg-[#FFEBE61A] border-[#FF8F73]'
                          }`}
                        >
                          <div className="flex items-center justify-between mb-2">
                            <span className="text-xs font-bold text-[#292A2E] flex items-center gap-1.5">
                              {test.isPass ? (
                                <FileCheck2 className="h-4 w-4 text-[#216E4E]" />
                              ) : (
                                <AlertTriangle className="h-4 w-4 text-[#BF2600]" />
                              )}
                              <span>Test Bench Certification #{test.id.slice(0, 8)}</span>
                            </span>
                            <span
                              className={`px-2 py-0.5 rounded text-xs font-bold ${
                                test.isPass
                                  ? 'bg-[#EFFFD6] text-[#216E4E] border border-[#6A9A23]'
                                  : 'bg-[#FFEBE6] text-[#BF2600] border border-[#FF8F73]'
                              }`}
                            >
                              {test.isPass ? 'PASSED (ISO 10100)' : 'FAILED'}
                            </span>
                          </div>

                          <div className="grid grid-cols-2 md:grid-cols-4 gap-3 text-xs mt-3">
                            <div className="p-2 rounded bg-[#FFFFFF] border border-[#0B120E1A]">
                              <span className="text-[#505258] block">Proof Pressure:</span>
                              <span className="font-mono font-bold text-[#292A2E]">
                                {test.testPressureBar} bar
                              </span>
                            </div>
                            <div className="p-2 rounded bg-[#FFFFFF] border border-[#0B120E1A]">
                              <span className="text-[#505258] block">Holding Time:</span>
                              <span className="font-mono font-bold text-[#292A2E]">
                                {test.holdingDurationSec} seconds
                              </span>
                            </div>
                            <div className="p-2 rounded bg-[#FFFFFF] border border-[#0B120E1A]">
                              <span className="text-[#505258] block">Pressure Decay:</span>
                              <span
                                className={`font-mono font-bold ${
                                  test.pressureDropBar <= 2.0 ? 'text-[#216E4E]' : 'text-[#BF2600]'
                                }`}
                              >
                                {test.pressureDropBar} bar
                              </span>
                            </div>
                            <div className="p-2 rounded bg-[#FFFFFF] border border-[#0B120E1A]">
                              <span className="text-[#505258] block">Tested At:</span>
                              <span className="text-[#292A2E]">
                                {new Date(test.testedAt).toLocaleString()}
                              </span>
                            </div>
                          </div>
                        </div>
                      ))}
                    </div>
                  ) : (
                    <div className="p-4 rounded-lg bg-[#F8F9FA] border border-[#0B120E1A] text-xs text-[#505258] text-center">
                      No hydraulic test record submitted yet for this serial number.
                    </div>
                  )}
                </div>

                {/* As-Built Component Genealogy Section */}
                <div>
                  <h4 className="text-xs font-bold text-[#292A2E] uppercase tracking-wider mb-2 flex items-center gap-1.5">
                    <Layers className="h-4 w-4 text-[#1868DB]" />
                    <span>As-Built Component Genealogy & Mill Heat Certificates</span>
                  </h4>

                  {selectedUnit.genealogyComponents && selectedUnit.genealogyComponents.length > 0 ? (
                    <div className="border border-[#0B120E24] rounded-lg overflow-hidden">
                      <table className="w-full text-left text-xs">
                        <thead className="bg-[#F8F9FA] text-[#505258] font-bold border-b border-[#0B120E24]">
                          <tr>
                            <th className="py-2.5 px-3">Part #</th>
                            <th className="py-2.5 px-3">Description</th>
                            <th className="py-2.5 px-3">Supplier Lot</th>
                            <th className="py-2.5 px-3">Heat # / Certificate</th>
                            <th className="py-2.5 px-3">Installed At</th>
                          </tr>
                        </thead>
                        <tbody className="divide-y divide-[#0B120E1A]">
                          {selectedUnit.genealogyComponents.map((comp) => (
                            <tr key={comp.id} className="hover:bg-[#F8F8F8]">
                              <td className="py-2.5 px-3 font-mono font-semibold text-[#292A2E]">
                                {comp.componentPartNumber}
                              </td>
                              <td className="py-2.5 px-3 text-[#505258]">
                                {comp.componentDescription}
                              </td>
                              <td className="py-2.5 px-3 font-mono text-[#292A2E]">
                                {comp.supplierLotNumber ?? '-'}
                              </td>
                              <td className="py-2.5 px-3 font-mono text-[#292A2E]">
                                {comp.heatNumber ?? comp.certificateNumber ?? '-'}
                              </td>
                              <td className="py-2.5 px-3 text-[#505258]">
                                {new Date(comp.installedAt).toLocaleDateString()}
                              </td>
                            </tr>
                          ))}
                        </tbody>
                      </table>
                    </div>
                  ) : (
                    <div className="p-4 rounded-lg bg-[#F8F9FA] border border-[#0B120E1A] text-xs text-[#505258] text-center">
                      Components will be tracked and bound during welding and assembly stages.
                    </div>
                  )}
                </div>
              </div>
            ) : (
              <div className="py-16 text-center text-xs text-[#505258]">
                Select a serialized unit on the left to inspect its As-Built traveler.
              </div>
            )}
          </div>
        </div>

        {/* Footer */}
        <div className="p-4 border-t border-[#0B120E24] bg-[#F8F9FA] flex justify-end">
          <button
            type="button"
            onClick={onClose}
            className="px-4 py-2 rounded-md text-xs font-semibold bg-[#FFFFFF] hover:bg-[#F1F2F4] text-[#292A2E] border border-[#0B120E24] transition-colors"
          >
            Close
          </button>
        </div>
      </div>
    </div>
  );
};
