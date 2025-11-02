import { useState } from "react";
import Modal from "./ui/Modal";
import Button from "./ui/Button";

interface AddServerModalProps {
  isOpen: boolean;
  onClose: () => void;
  onAdd: (server: { address: string; name: string; notes: string }) => void;
}

export default function AddServerModal({ isOpen, onClose, onAdd }: AddServerModalProps) {
  const [address, setAddress] = useState("");
  const [name, setName] = useState("");
  const [notes, setNotes] = useState("");

  const handleSubmit = () => {
    if (address.trim()) {
      onAdd({ address, name, notes });
      setAddress("");
      setName("");
      setNotes("");
      onClose();
    }
  };

  const presets = [
    { address: "1.1.1.1", name: "Cloudflare" },
    { address: "8.8.8.8", name: "Google" },
    { address: "223.5.5.5", name: "AliDNS" },
    { address: "119.29.29.29", name: "DNSPod" },
    { address: "114.114.114.114", name: "114DNS" },
  ];

  return (
    <Modal
      isOpen={isOpen}
      onClose={onClose}
      title="Add DNS Server"
      footer={
        <>
          <Button variant="secondary" onClick={onClose}>
            Cancel
          </Button>
          <Button variant="primary" onClick={handleSubmit}>
            Add Server
          </Button>
        </>
      }
    >
      <div className="space-y-4">
        <div>
          <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
            DNS Server Address *
          </label>
          <input
            type="text"
            value={address}
            onChange={(e) => setAddress(e.target.value)}
            className="w-full px-4 py-2 rounded-lg bg-white/50 dark:bg-gray-800/50 border border-white/30 focus:border-[var(--primary)] focus:outline-none focus:ring-2 focus:ring-[var(--primary)]/20 transition-all font-mono"
            placeholder="e.g., 1.1.1.1"
          />
        </div>

        <div>
          <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
            Name
          </label>
          <input
            type="text"
            value={name}
            onChange={(e) => setName(e.target.value)}
            className="w-full px-4 py-2 rounded-lg bg-white/50 dark:bg-gray-800/50 border border-white/30 focus:border-[var(--primary)] focus:outline-none focus:ring-2 focus:ring-[var(--primary)]/20 transition-all"
            placeholder="e.g., Cloudflare"
          />
        </div>

        <div>
          <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
            Notes
          </label>
          <textarea
            value={notes}
            onChange={(e) => setNotes(e.target.value)}
            className="w-full px-4 py-2 rounded-lg bg-white/50 dark:bg-gray-800/50 border border-white/30 focus:border-[var(--primary)] focus:outline-none focus:ring-2 focus:ring-[var(--primary)]/20 transition-all resize-none"
            rows={3}
            placeholder="Optional notes..."
          />
        </div>

        <div>
          <label className="block text-sm font-medium text-gray-700 dark:text-gray-300 mb-2">
            Quick Presets
          </label>
          <div className="grid grid-cols-2 gap-2">
            {presets.map((preset) => (
              <button
                key={preset.address}
                onClick={() => {
                  setAddress(preset.address);
                  setName(preset.name);
                }}
                className="px-3 py-2 text-sm rounded-lg bg-white/30 dark:bg-gray-800/30 hover:bg-white/40 dark:hover:bg-gray-800/40 border border-white/20 transition-all text-left"
              >
                <div className="font-medium text-gray-900 dark:text-white">{preset.name}</div>
                <div className="text-xs text-gray-600 dark:text-gray-400 font-mono">{preset.address}</div>
              </button>
            ))}
          </div>
        </div>
      </div>
    </Modal>
  );
}
