import { useEffect, useState } from 'react';

declare global {
  interface Window {
    Go: any;
    btreeInsert: (key: string, value: string) => string | null;
    btreeFind: (key: string) => string | { error: string };
    btreeDelete: (key: string) => string | null;
    btreeDump: () => BTreeNode;
  }
}

export interface BTreeNode {
  isLeaf: boolean;
  keys: string[];
  values?: string[];
  children?: BTreeNode[];
}

export const useWasm = () => {
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<Error | null>(null);

  useEffect(() => {
    const loadWasm = async () => {
      try {
        const go = new window.Go();
        const result = await WebAssembly.instantiateStreaming(
          fetch('/engine.wasm'),
          go.importObject
        );
        go.run(result.instance);
        setIsLoading(false);
      } catch (err) {
        console.error('Failed to load WASM:', err);
        setError(err instanceof Error ? err : new Error('Unknown error loading WASM'));
        setIsLoading(false);
      }
    };

    loadWasm();
  }, []);

  return { isLoading, error };
};
