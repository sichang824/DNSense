// Wails runtime type definitions
export namespace runtime {
  export function LogPrint(message: string): void;
  export function LogTrace(message: string): void;
  export function LogDebug(message: string): void;
  export function LogInfo(message: string): void;
  export function LogWarning(message: string): void;
  export function LogError(message: string): void;
  export function LogFatal(message: string): void;
  export function EventsOn(eventName: string, callback: (...args: any[]) => void): () => void;
  export function EventsOff(eventName: string): void;
  export function EventsOnce(eventName: string, callback: (...args: any[]) => void): void;
  export function EventsOnMultiple(eventName: string, callback: (...args: any[]) => void, maxCallbacks: number): () => void;
  export function EventsEmit(eventName: string, ...args: any[]): void;
}
