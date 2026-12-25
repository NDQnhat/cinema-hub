import React from "react";

export const StatCard = ({
    title,
    value,
    valueColor,
    icon,
}: {
    title: string;
    value: string;
    valueColor: string;
    icon: React.ReactNode;
}) => (
    <div className="bg-[#13161c] border border-[#2a2f3a] rounded p-6 flex items-start justify-between">
        <div>
            <p className="text-slate-400 text-sm uppercase tracking-wider">{title}</p>
            <span className={`text-4xl font-bold ${valueColor}`}>{value}</span>
        </div>
        <div className="p-3 bg-[#1a1d24] rounded border border-[#2a2f3a]">
            {typeof icon === "string" ? (
                <span className="text-slate-400 text-lg font-bold">{icon}</span>
            ) : (
                <span className="text-slate-400">{icon}</span>
            )}
        </div>
    </div>
);
