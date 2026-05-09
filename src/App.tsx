import { useState, useEffect } from 'react'
import { useWasm } from './useWasm'
import type { BTreeNode } from './useWasm'

const NodeView = ({ node }: { node: BTreeNode }) => {
  return (
    <div className="flex flex-col items-center">
      {/* Node Box */}
      <div className={`brutal-card ${node.isLeaf ? 'bg-white' : 'bg-gray-200'} min-w-[60px] mb-4`}>
        <div className="text-[9px] font-bold border-b-2 border-black px-1 uppercase tracking-tighter bg-black text-white">
          {node.isLeaf ? 'L' : 'I'}
        </div>
        <div className="flex divide-x-2 divide-black">
          {node.keys.map((key, i) => (
            <div key={i} className="px-1.5 py-0.5 text-[10px] font-bold group relative whitespace-nowrap">
              {key}
              {node.isLeaf && node.values && (
                <div className="absolute hidden group-hover:block bottom-full left-0 mb-[-2px] bg-yellow-200 brutal-border px-1 text-[9px] z-10">
                  {node.values[i]}
                </div>
              )}
            </div>
          ))}
        </div>
      </div>
      
      {/* Children and Edges */}
      {!node.isLeaf && node.children && node.children.length > 0 && (
        <div className="flex flex-col items-center">
          {/* Vertical line from parent */}
          <div className="w-[2px] h-4 bg-black mt-[-16px]"></div>
          
          <div className="flex items-start gap-4">
            {node.children.map((child, i) => (
              <div key={i} className="flex flex-col items-center relative">
                {/* Horizontal line connector - perfectly bridging the gap */}
                {node.children!.length > 1 && (
                  <div className={`absolute top-0 h-[2px] bg-black 
                    ${i === 0 ? 'left-1/2 -right-2' : 
                      i === node.children!.length - 1 ? '-left-2 right-1/2' : 
                      '-left-2 -right-2'}`} 
                  />
                )}
                {/* Vertical line to child */}
                <div className="w-[2px] h-4 bg-black relative"></div>
                <NodeView node={child} />
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  )
}

function App() {
  const { isLoading, error } = useWasm()
  const [key, setKey] = useState('')
  const [value, setValue] = useState('')
  const [searchKey, setSearchKey] = useState('')
  const [foundValue, setFoundValue] = useState<string | null>(null)
  const [message, setMessage] = useState('')
  const [treeData, setTreeData] = useState<BTreeNode | null>(null)

  useEffect(() => {
    if (!isLoading && !error) {
      updateTree()
    }
  }, [isLoading, error])

  const updateTree = () => {
    try {
      const data = window.btreeDump()
      setTreeData(data)
    } catch (e) {
      console.error('Failed to dump tree', e)
    }
  }

  if (isLoading) return <div className="p-4 text-xs font-bold">BOOTING_ENGINE...</div>
  if (error) return <div className="p-4 text-xs font-bold bg-black text-white">FATAL_ERROR: {error.message}</div>

  const handleInsert = () => {
    const err = window.btreeInsert(key, value)
    if (err) {
      setMessage(`ERR: ${err}`)
    } else {
      setMessage(`OK: INS ${key}`)
      setKey('')
      setValue('')
      updateTree()
    }
  }

  const handleFind = () => {
    const result = window.btreeFind(searchKey)
    if (typeof result === 'object' && result !== null && 'error' in result) {
      setFoundValue(null)
      setMessage(`ERR: ${result.error}`)
    } else {
      setFoundValue(result as string)
      setMessage(`OK: FND ${searchKey}`)
    }
  }

  const handleDelete = () => {
    const err = window.btreeDelete(searchKey)
    if (err) {
      setMessage(`ERR: ${err}`)
    } else {
      setMessage(`OK: DEL ${searchKey}`)
      setFoundValue(null)
      updateTree()
    }
  }

  return (
    <div className="flex flex-col h-screen overflow-hidden text-xs">
      <header className="brutal-border border-t-0 border-l-0 border-r-0 bg-black text-white px-2 py-1 flex justify-between items-center">
        <h1 className="font-bold uppercase tracking-tighter">EKTOS_BTREE_ENGINE_WASM</h1>
        <div className="text-[10px]">V0.0.1_STABLE</div>
      </header>

      <div className="flex flex-1 overflow-hidden">
        {/* Sidebar Controls */}
        <aside className="w-64 brutal-border border-t-0 border-b-0 border-l-0 flex flex-col gap-[-2px]">
          <section className="p-2 border-b-2 border-black">
            <h2 className="font-bold uppercase mb-2">Write</h2>
            <div className="flex flex-col gap-1">
              <input 
                className="brutal-input text-xs"
                placeholder="KEY" 
                value={key} 
                onChange={e => setKey(e.target.value)} 
              />
              <input 
                className="brutal-input text-xs"
                placeholder="VALUE" 
                value={value} 
                onChange={e => setValue(e.target.value)} 
              />
              <button className="brutal-btn text-xs w-full" onClick={handleInsert}>INSERT</button>
            </div>
          </section>

          <section className="p-2 border-b-2 border-black">
            <h2 className="font-bold uppercase mb-2">Read/Del</h2>
            <div className="flex flex-col gap-1">
              <input 
                className="brutal-input text-xs"
                placeholder="TARGET_KEY" 
                value={searchKey} 
                onChange={e => setSearchKey(e.target.value)} 
              />
              <div className="flex gap-1">
                <button className="brutal-btn text-xs flex-1" onClick={handleFind}>FIND</button>
                <button className="brutal-btn text-xs flex-1 bg-gray-200" onClick={handleDelete}>DEL</button>
              </div>
              {foundValue && (
                <div className="mt-1 p-1 brutal-border bg-yellow-50 text-[10px]">
                  VAL: {foundValue}
                </div>
              )}
            </div>
          </section>

          <div className="mt-auto p-2 border-t-2 border-black bg-gray-100">
            <div className="font-bold uppercase mb-1 underline">Log</div>
            <div className="text-[10px] break-all">{message || "WAITING_CMD..."}</div>
          </div>
        </aside>

        {/* Visualization Area */}
        <main className="flex-1 overflow-auto p-8 bg-[#fafafa]">
          <div className="flex justify-center">
            {treeData ? <NodeView node={treeData} /> : <div className="opacity-50 uppercase">Empty_Tree</div>}
          </div>
        </main>
      </div>

      <footer className="brutal-border border-b-0 border-l-0 border-r-0 px-2 py-0.5 text-[9px] uppercase tracking-widest bg-gray-100 flex justify-between">
        <span>MEM: STABLE</span>
        <span>OPS: READY</span>
      </footer>
    </div>
  )
}

export default App
