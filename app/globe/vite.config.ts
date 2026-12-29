/// <reference types="node" />
import {fileURLToPath} from 'node:url';

const asset=(path:string)=>fileURLToPath(new URL(path,import.meta.url));
export default {
  server:{fs:{allow:[asset('.'),asset('../../node_modules')]}}
};
