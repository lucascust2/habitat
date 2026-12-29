import {lang,type Lang} from '../locale.ts';
import {en,type Messages} from './en.ts';
import {pt} from './pt.ts';
import {es} from './es.ts';

const catalogs:Record<Lang,Messages>={en,pt,es};
export const t=catalogs[lang];
