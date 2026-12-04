// Ilustrações SVG do visual "grimório". O texto é fixo, escrito aqui (nunca vem do usuário
// nem da IA), por isso <Ilus> pode inserir com dangerouslySetInnerHTML.

// cores das ilustrações (as mesmas do CSS)
const K = {
  noite: '#1C1230', ameixa: '#33204F', ameixa2: '#4A2F6E', ouro: '#E2AE4A', ouroClaro: '#F6DC97',
  salvia: '#86B394', salviaEsc: '#4F7D63', roma: '#E2577A', rosa: '#F4A6B8', lavanda: '#B49CE8',
  pergaminho: '#F8F0E2', tinta: '#2A1B3F', terracota: '#C8693F', creme: '#FFF6E3', madeira: '#8A5A3B',
};
const L = `stroke="${K.tinta}" stroke-width="2.2" stroke-linejoin="round" stroke-linecap="round"`;

// rostinho das flores: olhos fechados de contente, bochechas e sorriso
const rosto = (x, y, s = 1, piscando = false) => `
  <g transform="translate(${x} ${y}) scale(${s})" fill="none" ${L}>
    ${piscando ? '<path d="M-5 -1 l3 0"/>' : '<path d="M-6 0 q2 -2.5 4 0"/>'}<path d="M2 0 q2 -2.5 4 0"/>
    <path d="M-2.5 3.5 q2.5 2.5 5 0"/>
  </g>
  <circle cx="${x - 7 * s}" cy="${y + 3 * s}" r="${1.8 * s}" fill="${K.roma}" opacity=".55"/>
  <circle cx="${x + 7 * s}" cy="${y + 3 * s}" r="${1.8 * s}" fill="${K.roma}" opacity=".55"/>`;

// flor de pétalas redondas, com rosto no miolo
function flor(x, y, r, petala, miolo, n = 7, piscando = false) {
  const petalas = Array.from({ length: n }, (_, i) => {
    const a = (i / n) * Math.PI * 2;
    return `<ellipse cx="${(x + Math.cos(a) * r).toFixed(1)}" cy="${(y + Math.sin(a) * r).toFixed(1)}" rx="${r * .62}" ry="${r * .44}"
      transform="rotate(${(a * 180 / Math.PI).toFixed(0)} ${(x + Math.cos(a) * r).toFixed(1)} ${(y + Math.sin(a) * r).toFixed(1)})" fill="${petala}" ${L}/>`;
  }).join('');
  return petalas + `<circle cx="${x}" cy="${y}" r="${r * .72}" fill="${miolo}" ${L}/>` + rosto(x, y + 1, r / 13, piscando);
}

const estrela = (x, y, s, cor = K.ouro) => `<path d="M${x} ${y - s} Q${x + s * .2} ${y - s * .2} ${x + s} ${y} Q${x + s * .2} ${y + s * .2} ${x} ${y + s} Q${x - s * .2} ${y + s * .2} ${x - s} ${y} Q${x - s * .2} ${y - s * .2} ${x} ${y - s}Z" fill="${cor}"/>`;

// chapéu de bruxa com a aba em (x, y); s = escala, giro em graus
const chapeu = (x, y, s = 1, giro = 0) => `<g transform="translate(${x} ${y}) rotate(${giro}) scale(${s})">
    <path d="M-26 -6 Q-14 -30 -6 -46 Q2 -62 26 -66 Q12 -52 12 -36 Q14 -18 24 -6 Z" fill="${K.ameixa2}" ${L}/>
    <path d="M-24 -10 Q0 -2 22 -10 L24 -4 Q0 4 -26 -4 Z" fill="${K.roma}" ${L}/>
    <rect x="-6" y="-11" width="10" height="9" rx="1.5" fill="none" stroke="${K.ouro}" stroke-width="2.4"/>
    <ellipse cx="0" cy="0" rx="44" ry="8" fill="${K.ameixa}" ${L}/>
    ${estrela(-8, -30, 3.5, K.ouroClaro)}${estrela(8, -46, 2.5, K.ouroClaro)}
  </g>`;

export const SVG = {
  // estante da bruxa, ao lado do resumo da revisão
  estante: `<svg viewBox="0 -34 352 304">
    <path d="M38 266 V96 Q38 14 170 14 Q302 14 302 96 V266 Z" fill="${K.ameixa}" ${L}/>
    ${estrela(92, 54, 6)}${estrela(250, 104, 4, K.ouroClaro)}${estrela(120, 92, 3, K.ouroClaro)}${estrela(196, 40, 4)}
    <circle cx="236" cy="62" r="24" fill="${K.ouro}"/><circle cx="247" cy="54" r="21" fill="${K.ameixa}"/>
    <!-- ervas secando, penduradas -->
    <path d="M70 40 V78 M96 32 V70" fill="none" stroke="${K.ouroClaro}" stroke-width="1.6"/>
    <g fill="${K.salvia}" ${L}><ellipse cx="64" cy="84" rx="5" ry="10" transform="rotate(25 64 84)"/><ellipse cx="76" cy="86" rx="5" ry="10" transform="rotate(-25 76 86)"/><ellipse cx="70" cy="94" rx="5" ry="11"/></g>
    <g fill="${K.lavanda}" ${L}><ellipse cx="96" cy="74" rx="4" ry="6"/><ellipse cx="92" cy="84" rx="4" ry="6"/><ellipse cx="100" cy="84" rx="4" ry="6"/><ellipse cx="96" cy="94" rx="4" ry="6"/></g>
    <!-- prateleira de cima -->
    <rect x="30" y="160" width="280" height="12" rx="3" fill="${K.madeira}" ${L}/>
    <!-- grimórios -->
    <rect x="52" y="96" width="20" height="64" rx="2" fill="${K.roma}" ${L}/><path d="M52 108 h20 M52 148 h20" stroke="${K.ouro}" stroke-width="3"/>
    <rect x="72" y="104" width="24" height="56" rx="2" fill="${K.lavanda}" ${L}/><circle cx="84" cy="128" r="5" fill="${K.ouro}" ${L}/>
    <rect x="96" y="90" width="17" height="70" rx="2" fill="${K.salviaEsc}" ${L}/><path d="M96 100 h17 M96 104 h17" stroke="${K.ouroClaro}" stroke-width="2"/>
    <rect x="113" y="104" width="16" height="58" rx="2" fill="${K.ouro}" ${L} transform="rotate(14 113 160)"/>
    <!-- frasco de poção -->
    <circle cx="158" cy="138" r="21" fill="${K.pergaminho}" ${L}/>
    <path d="M139 142 a19 19 0 0 0 38 0 Z" fill="${K.salvia}"/>
    <circle cx="158" cy="138" r="21" fill="none" ${L}/>
    <circle cx="151" cy="148" r="2.5" fill="${K.creme}"/><circle cx="163" cy="152" r="1.6" fill="${K.creme}"/>
    <rect x="151" y="104" width="14" height="15" fill="${K.pergaminho}" ${L}/><rect x="149" y="97" width="18" height="9" rx="2" fill="${K.madeira}" ${L}/>
    <path d="M147 120 q11 6 22 0" fill="none" stroke="${K.roma}" stroke-width="2.5"/>
    <!-- cristais -->
    <path d="M192 160 L198 118 L208 104 L214 120 L212 160 Z" fill="${K.lavanda}" ${L}/>
    <path d="M206 160 L214 132 L224 124 L230 140 L226 160 Z" fill="${K.rosa}" ${L}/>
    <path d="M186 160 L190 140 L198 134 L200 160 Z" fill="${K.salvia}" ${L}/>
    <path d="M203 112 L206 140" stroke="${K.creme}" stroke-width="2" opacity=".8"/>
    <!-- vela -->
    <circle cx="256" cy="108" r="20" fill="${K.ouro}" opacity=".22"/>
    <rect x="248" y="118" width="18" height="42" rx="3" fill="${K.creme}" ${L}/>
    <path d="M248 124 q4 8 6 0 q3 12 6 0" fill="${K.creme}" ${L}/>
    <path d="M257 99 q8 9 0 17 q-8 -8 0 -17 Z" fill="${K.ouro}" ${L}/>
    <!-- vaso com flor sorridente -->
    <path d="M276 140 h30 l-4 20 h-22 Z" fill="${K.terracota}" ${L}/>
    <path d="M291 140 V112" stroke="${K.salviaEsc}" stroke-width="3"/>
    <path d="M291 128 q12 -8 14 -2 q-6 6 -14 2 Z" fill="${K.salvia}" ${L}/>
    ${flor(291, 100, 12, K.rosa, K.ouro, 7)}
    <!-- prateleira de baixo -->
    <rect x="30" y="250" width="280" height="12" rx="3" fill="${K.madeira}" ${L}/>
    <!-- caldeirão borbulhando -->
    <path d="M60 212 q0 38 40 38 q40 0 40 -38 Z" fill="${K.noite}" ${L}/>
    <ellipse cx="100" cy="212" rx="44" ry="9" fill="${K.salvia}" ${L}/>
    <circle cx="88" cy="200" r="6" fill="${K.salvia}" ${L}/><circle cx="108" cy="194" r="8" fill="${K.salvia}" ${L}/><circle cx="120" cy="204" r="4" fill="${K.salvia}" ${L}/>
    <path d="M98 184 q-8 -10 2 -16 q10 -6 2 -16" fill="none" stroke="${K.lavanda}" stroke-width="2.5" stroke-linecap="round"/>
    ${estrela(118, 176, 5, K.ouroClaro)}
    <!-- carta de tarô encostada -->
    <g transform="rotate(-8 184 216)">
      <rect x="160" y="184" width="44" height="66" rx="4" fill="${K.pergaminho}" ${L}/>
      <rect x="165" y="189" width="34" height="56" rx="2" fill="none" stroke="${K.ouro}" stroke-width="2"/>
      <circle cx="182" cy="212" r="9" fill="${K.ouro}"/>
      <path d="M182 196 v4 M182 224 v4 M166 212 h4 M194 212 h4" stroke="${K.ouro}" stroke-width="2"/>
      <path d="M176 236 h12" stroke="${K.tinta}" stroke-width="2"/>
    </g>
    <!-- cogumelo e livros deitados -->
    <path d="M222 250 v-16 h10 v16" fill="${K.creme}" ${L}/>
    <path d="M212 236 q15 -26 30 0 Z" fill="${K.roma}" ${L}/><circle cx="222" cy="228" r="2.5" fill="${K.creme}"/><circle cx="232" cy="231" r="2" fill="${K.creme}"/>
    <rect x="250" y="236" width="50" height="14" rx="2" fill="${K.salviaEsc}" ${L}/>
    <rect x="254" y="222" width="42" height="14" rx="2" fill="${K.lavanda}" ${L}/>
    <rect x="258" y="208" width="34" height="14" rx="2" fill="${K.roma}" ${L}/>
    <!-- vassoura encostada na janela -->
    <path d="M330 120 L308 238" stroke="${K.madeira}" stroke-width="5" stroke-linecap="round"/>
    <path d="M306 228 q-14 18 -14 38 h30 q2 -20 -6 -36 Z" fill="${K.ouro}" ${L}/>
    <path d="M300 246 q2 10 2 20 M310 244 v22" stroke="${K.madeira}" stroke-width="1.6" fill="none"/>
    <path d="M304 232 l12 3" stroke="${K.roma}" stroke-width="4"/>
    <!-- chapéu de bruxa no alto da janela -->
    ${chapeu(170, 18, 1, -8)}
  </svg>`,

  // jardim que cresce no pé da lateral
  jardim: `<svg viewBox="0 0 300 140" preserveAspectRatio="xMidYMax meet">
    <!-- abóbora apoiada no morrinho -->
    <path d="M157 94 q-1 -7 4 -11" fill="none" stroke="${K.madeira}" stroke-width="4" stroke-linecap="round"/>
    <path d="M160 88 q8 -9 14 -2 q-3 2 -7 0" fill="none" stroke="${K.salvia}" stroke-width="2" stroke-linecap="round"/>
    <ellipse cx="147" cy="107" rx="11" ry="13" fill="${K.terracota}" stroke="${K.noite}" stroke-width="2"/>
    <ellipse cx="167" cy="107" rx="11" ry="13" fill="${K.terracota}" stroke="${K.noite}" stroke-width="2"/>
    <ellipse cx="157" cy="107" rx="12" ry="14" fill="#DE8443" stroke="${K.noite}" stroke-width="2"/>
    <ellipse cx="151" cy="101" rx="2.2" ry="4.5" fill="${K.creme}" opacity=".35"/>
    <!-- lanterna acesa no chão, antes da tulipa -->
    <g transform="translate(4 -9)">
    <circle cx="19" cy="114" r="16" fill="${K.ouroClaro}" opacity=".22"/>
    <path d="M19 90 a4.5 4.5 0 1 1 0.1 0" fill="none" stroke="${K.ouroClaro}" stroke-width="1.8"/>
    <path d="M8 105 L19 95 L30 105 Z" fill="${K.ameixa}" stroke="${K.noite}" stroke-width="2"/>
    <rect x="10" y="105" width="18" height="24" rx="2.5" fill="${K.ouroClaro}" stroke="${K.noite}" stroke-width="2"/>
    <path d="M19 109 q5 6 0 12 q-5 -6 0 -12 Z" fill="${K.ouro}"/>
    <path d="M15 105 V129 M23 105 V129" stroke="${K.noite}" stroke-width="1.3"/>
    <rect x="7" y="128" width="24" height="6" rx="1.5" fill="${K.ameixa}" stroke="${K.noite}" stroke-width="2"/>
    </g>
    <!-- sapinho entre a flor rosa e o cogumelo (só os olhinhos, sem rosto) -->
    <g transform="translate(0 -6)">
    <ellipse cx="214" cy="114" rx="12" ry="8.5" fill="${K.salvia}" stroke="${K.noite}" stroke-width="2"/>
    <circle cx="207.5" cy="106" r="4.6" fill="${K.salvia}" stroke="${K.noite}" stroke-width="2"/>
    <circle cx="220.5" cy="106" r="4.6" fill="${K.salvia}" stroke="${K.noite}" stroke-width="2"/>
    <circle cx="207.5" cy="105.5" r="2.2" fill="${K.noite}"/><circle cx="220.5" cy="105.5" r="2.2" fill="${K.noite}"/>
    <circle cx="208.3" cy="104.7" r=".8" fill="${K.creme}"/><circle cx="221.3" cy="104.7" r=".8" fill="${K.creme}"/>
    <ellipse cx="214" cy="116" rx="6" ry="3.5" fill="${K.creme}" opacity=".45"/>
    </g>
    <path d="M0 140 Q40 112 80 124 Q130 104 180 122 Q230 106 300 120 V140 Z" fill="${K.ameixa2}"/>
    <g stroke="${K.salvia}" stroke-width="3" fill="none" stroke-linecap="round">
      <path d="M48 140 Q44 100 52 70"/><path d="M118 140 Q124 96 116 58"/><path d="M196 140 Q190 104 200 76"/><path d="M256 140 Q262 112 254 92"/>
    </g>
    <g fill="${K.salvia}"><ellipse cx="40" cy="110" rx="12" ry="5" transform="rotate(-30 40 110)"/><ellipse cx="128" cy="104" rx="13" ry="5" transform="rotate(30 128 104)"/><ellipse cx="184" cy="116" rx="12" ry="5" transform="rotate(-35 184 116)"/></g>
    <!-- lavanda -->
    <g fill="${K.lavanda}">${[0, 1, 2, 3, 4].map(i => `<ellipse cx="${84 + (i % 2) * 6}" cy="${64 + i * 9}" rx="4" ry="6"/>`).join('')}</g>
    <path d="M87 140 Q86 110 86 66" stroke="${K.salviaEsc}" stroke-width="2.5" fill="none"/>
    <!-- tulipa -->
    <path d="M38 72 q14 -26 28 0 q-2 18 -14 20 q-12 -2 -14 -20 Z" fill="${K.roma}" stroke="${K.noite}" stroke-width="2"/>
    <path d="M45 64 l7 10 l7 -10" fill="none" stroke="${K.noite}" stroke-width="2"/>
    ${flor(116, 52, 13, K.creme, K.ouro, 9, true)}
    ${flor(200, 70, 11, K.rosa, K.ouro, 6)}
    <!-- cogumelo -->
    <path d="M240 140 v-18 h14 v18" fill="${K.creme}" stroke="${K.noite}" stroke-width="2"/>
    <path d="M228 124 q19 -30 38 0 Z" fill="${K.roma}" stroke="${K.noite}" stroke-width="2"/>
    <circle cx="240" cy="114" r="3" fill="${K.creme}"/><circle cx="253" cy="117" r="2.5" fill="${K.creme}"/>
    <!-- vaga-lumes -->
    ${[[176, 50], [234, 84], [98, 22], [270, 42]].map(([x, y]) => `<circle cx="${x}" cy="${y}" r="5" fill="${K.ouroClaro}" opacity=".25"/><circle cx="${x}" cy="${y}" r="1.8" fill="${K.ouroClaro}"/>`).join('')}
    ${estrela(150, 30, 4, K.ouroClaro)}${estrela(276, 70, 5)}${estrela(44, 34, 3, K.ouroClaro)}${estrela(176, 80, 2.5, K.ouroClaro)}
  </svg>`,

  // galho florido no canto do chat
  ramo: `<svg viewBox="0 0 120 90">
    <path d="M120 6 Q80 10 60 30 Q44 46 20 50" fill="none" stroke="${K.salviaEsc}" stroke-width="2.5" stroke-linecap="round"/>
    <g fill="${K.salvia}" ${L}><ellipse cx="88" cy="20" rx="9" ry="4" transform="rotate(-20 88 20)"/><ellipse cx="50" cy="42" rx="9" ry="4" transform="rotate(20 50 42)"/></g>
    ${flor(68, 26, 8, K.lavanda, K.ouro, 6)}
    ${flor(24, 50, 7, K.rosa, K.ouro, 6, true)}
  </svg>`,

  'lua-marca': `<svg viewBox="0 0 40 40"><circle cx="20" cy="20" r="18" fill="${K.ouro}"/><circle cx="27" cy="15" r="15" fill="${K.ameixa}"/>${estrela(29, 27, 4, K.ouroClaro)}</svg>`,
  'lua-crescente': `<svg viewBox="0 0 40 40"><circle cx="20" cy="20" r="15" fill="${K.ouro}" ${L}/><circle cx="26" cy="15" r="12" fill="${K.pergaminho}"/>${estrela(32, 30, 4)}</svg>`,
  vela: `<svg viewBox="0 0 24 24"><rect x="8" y="10" width="8" height="12" rx="1.5" fill="${K.creme}" ${L}/><path d="M12 2 q4 4 0 7 q-4 -3 0 -7Z" fill="${K.ouro}" ${L}/></svg>`,
  'vela-mini': `<svg viewBox="0 0 24 24"><rect x="8" y="11" width="8" height="11" rx="1.5" fill="${K.creme}" stroke="${K.terracota}" stroke-width="2"/><path d="M12 2 q4 4 0 7 q-4 -3 0 -7Z" fill="${K.ouro}"/></svg>`,
  broto: `<svg viewBox="0 0 24 24"><path d="M12 22 V12" stroke="${K.salviaEsc}" stroke-width="2.4"/><path d="M12 13 q-8 0 -8 -8 q8 0 8 8Z" fill="${K.salvia}" ${L}/><path d="M12 11 q7 0 7 -7 q-7 0 -7 7Z" fill="${K.salvia}" ${L}/></svg>`,
  cristal: `<svg viewBox="0 0 24 24"><path d="M6 22 L8 9 L12 3 L16 9 L18 22 Z" fill="${K.rosa}" ${L}/><path d="M12 3 V22 M8 9 h8" stroke="${K.tinta}" stroke-width="1.4" opacity=".5"/></svg>`,
  'cristal-mini': `<svg viewBox="0 0 24 24"><path d="M6 22 L8 9 L12 3 L16 9 L18 22 Z" fill="${K.lavanda}"/></svg>`,
  bola: `<svg viewBox="0 0 32 32"><circle cx="16" cy="14" r="11" fill="${K.lavanda}" ${L}/><path d="M10 10 q3 -4 7 -3" stroke="${K.creme}" stroke-width="2.2" fill="none" stroke-linecap="round"/>${estrela(19, 16, 3.5, K.creme)}<path d="M8 30 h16 l-3 -6 h-10 Z" fill="${K.madeira}" ${L}/></svg>`,
  canto: `<svg viewBox="0 0 40 40" fill="none" stroke="${K.ouro}" stroke-width="2" stroke-linecap="round"><path d="M4 36 V12 Q4 4 12 4 H36"/><path d="M10 30 V16 Q10 10 16 10 H30"/><circle cx="4" cy="4" r="2.5" fill="${K.ouro}"/>${estrela(22, 22, 4)}</svg>`,
  // fases da lua para as notas: quanto mais fácil, mais cheia
  'lua-nova': `<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="10" fill="${K.ameixa2}" stroke="${K.ouro}" stroke-width="1.8"/></svg>`,
  'lua-quarto': `<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="10" fill="${K.ameixa2}" stroke="${K.ouro}" stroke-width="1.8"/><path d="M12 2 A10 10 0 0 1 12 22 A5 10 0 0 0 12 2Z" fill="${K.ouro}"/></svg>`,
  'lua-gibosa': `<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="10" fill="${K.ameixa2}" stroke="${K.ouro}" stroke-width="1.8"/><path d="M12 2 A10 10 0 0 1 12 22 A5 10 0 0 1 12 2Z" fill="${K.ouro}"/></svg>`,
  // flor comemorando (subiu de nível): braços de folha para cima, chapéu e confete
  'flor-festa': `<svg viewBox="0 0 170 190">
    ${[[20, 40, K.ouro], [146, 30, K.lavanda], [30, 110, K.roma], [150, 100, K.salvia], [100, 14, K.roma], [60, 18, K.salvia]].map(([x, y, c], i) => `<rect x="${x}" y="${y}" width="8" height="4" rx="1" fill="${c}" transform="rotate(${i * 37} ${x} ${y})"/>`).join('')}
    ${estrela(130, 60, 6)}${estrela(34, 74, 5, K.ouroClaro)}${estrela(80, 6, 4)}
    <path d="M62 150 h46 l-6 34 h-34 Z" fill="${K.terracota}" ${L}/><rect x="58" y="144" width="54" height="10" rx="3" fill="${K.terracota}" ${L}/>
    <path d="M85 144 V98" stroke="${K.salviaEsc}" stroke-width="4"/>
    <path d="M85 128 q-30 -4 -40 -38 q22 6 40 30 Z" fill="${K.salvia}" ${L}/>
    <path d="M85 122 q30 -6 40 -40 q-22 8 -40 32 Z" fill="${K.salvia}" ${L}/>
    ${Array.from({ length: 9 }, (_, i) => { const a = i / 9 * Math.PI * 2, x = 85 + Math.cos(a) * 25, y = 78 + Math.sin(a) * 25;
      return `<ellipse cx="${x.toFixed(1)}" cy="${y.toFixed(1)}" rx="15" ry="10" transform="rotate(${(a * 180 / Math.PI).toFixed(0)} ${x.toFixed(1)} ${y.toFixed(1)})" fill="${K.rosa}" ${L}/>`; }).join('')}
    <circle cx="85" cy="78" r="20" fill="${K.ouro}" ${L}/>
    <g fill="none" ${L}><path d="M74 75 q3 -5 6 0"/><path d="M90 75 q3 -5 6 0"/></g>
    <path d="M77 82 q8 10 16 0 Z" fill="${K.roma}" ${L}/>
    <circle cx="71" cy="83" r="3" fill="${K.roma}" opacity=".5"/><circle cx="99" cy="83" r="3" fill="${K.roma}" opacity=".5"/>
    ${chapeu(88, 56, .55, 10)}
  </svg>`,

  // gato preto dormindo de chapéu (tudo em dia)
  gato: `<svg viewBox="0 0 240 170">
    <circle cx="196" cy="34" r="16" fill="${K.ouro}"/><circle cx="204" cy="28" r="14" fill="${K.pergaminho}"/>
    ${estrela(40, 30, 5)}${estrela(150, 18, 3.5, K.ouro)}
    <ellipse cx="120" cy="150" rx="96" ry="16" fill="${K.roma}" ${L}/>
    <path d="M40 140 q4 -12 20 -12 h120 q16 0 20 12" fill="${K.rosa}" ${L}/>
    <path d="M60 132 q-6 -52 50 -58 q58 -4 74 40 q6 18 -4 22 Z" fill="${K.noite}" ${L}/>
    <path d="M176 134 q30 -2 26 -26 q-2 -12 -12 -10" fill="none" stroke="${K.noite}" stroke-width="10" stroke-linecap="round"/>
    <circle cx="70" cy="112" r="26" fill="${K.noite}" ${L}/>
    <path d="M50 98 l-2 -22 l16 12 Z M78 88 l10 -18 l4 22 Z" fill="${K.noite}" ${L}/>
    <g fill="none" stroke="${K.ouroClaro}" stroke-width="2.2" stroke-linecap="round"><path d="M56 112 q5 4 10 0"/><path d="M74 112 q5 4 10 0"/></g>
    <path d="M68 122 l2 2 l2 -2" stroke="${K.rosa}" stroke-width="2" fill="none"/>
    ${chapeu(66, 86, .62, -14)}
    <text x="104" y="70" font-family="Fraunces, serif" font-weight="700" font-size="18" fill="${K.lavanda}">z</text>
    <text x="118" y="54" font-family="Fraunces, serif" font-weight="700" font-size="24" fill="${K.lavanda}">z</text>
    <rect x="200" y="112" width="14" height="30" rx="2" fill="${K.creme}" ${L}/>
    <path d="M207 96 q7 8 0 14 q-7 -6 0 -14 Z" fill="${K.ouro}" ${L}/>
  </svg>`,

  chapeu: `<svg viewBox="-50 -72 100 84">${chapeu(0, 0, 1, 0)}</svg>`,

  'lua-cheia': `<svg viewBox="0 0 24 24"><circle cx="12" cy="12" r="10" fill="${K.ouro}" stroke="${K.ouro}" stroke-width="1.8"/><circle cx="9" cy="9" r="2" fill="${K.ouroClaro}"/><circle cx="15" cy="15" r="1.4" fill="${K.ouroClaro}"/></svg>`,
};
