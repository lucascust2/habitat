export function need<T>(value:T|null|undefined,what:string):T{
  if(value==null)throw new Error('Missing '+what);
  return value;
}
export function $<T extends HTMLElement=HTMLElement>(id:string,type?:new()=>T):T{
  const node=document.getElementById(id);
  if(!(node instanceof (type??HTMLElement)))throw new Error('Missing #'+id);
  return node as T;
}
export function query<T extends Element=HTMLElement>(selector:string,parent:ParentNode=document):T{
  return need(parent.querySelector<T>(selector),selector);
}
