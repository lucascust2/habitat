// MapLibre transfers each buffer to a worker. Keep an independent copy for the second pane.
type Load=(url:string,signal:AbortSignal)=>Promise<ArrayBuffer>;
interface Job {
  controller:AbortController;
  consumers:number;
  result:Promise<ArrayBuffer>;
}

export function tileCache(load:Load,limit=24*1024*1024){
  const ready=new Map<string,ArrayBuffer>(),pending=new Map<string,Job>();
  let bytes=0;
  return async function read(url:string,signal:AbortSignal){
    signal.throwIfAborted();
    const value=ready.get(url);
    if(value){
      ready.delete(url);
      ready.set(url,value);
      return value.slice(0);
    }
    let job=pending.get(url);
    if(!job){
      const controller=new AbortController();
      const result:Promise<ArrayBuffer>=load(url,controller.signal).then(data=>{
        controller.signal.throwIfAborted();
        if(data.byteLength<=limit){
          ready.set(url,data);
          bytes+=data.byteLength;
          for(const [oldest,buffer] of ready){
            if(bytes<=limit)break;
            bytes-=buffer.byteLength;
            ready.delete(oldest);
          }
        }
        return data;
      }).finally(()=>{
        if(pending.get(url)?.controller===controller)pending.delete(url);
      });
      job={controller,consumers:0,result};
      pending.set(url,job);
    }
    const current=job;
    current.consumers++;
    const release=()=>{
      if(--current.consumers===0&&pending.get(url)===current){
        pending.delete(url);
        current.controller.abort();
      }
    };
    signal.addEventListener('abort',release,{once:true});
    try{
      const data=await current.result;
      signal.throwIfAborted();
      return data.slice(0);
    }finally{
      signal.removeEventListener('abort',release);
    }
  };
}
