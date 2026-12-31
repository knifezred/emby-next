import{G as i,J as e,K as t,X as n,Y as r,Z as a,c,g,p,r as l,s,t as d}from"./use-memo-pOnwj7Ab.js";import{E,F,I,L,M,_,a as v,b,h,n as f,o,r as C,s as U,t as P,x}from"./browser-BMU4MkOI.js";import{Ct as D,G,J as k,K,L as j,N,Q,T,V,Y,Z,at as R,bt as W,pt as B,tt as S,vt as H,w,z}from"./index-BsC_7AgC.js";import{t as O}from"./light-pFp3cMMU.js";function A(e){return e.replace(/#|\(|\)|,|\s|\./g,`_`)}var ee=K({name:`FadeInExpandTransition`,props:{appear:Boolean,group:Boolean,mode:String,onLeave:Function,onAfterLeave:Function,onAfterEnter:Function,width:Boolean,reverse:Boolean},setup(e,{slots:t}){function n(t){e.width?t.style.maxWidth=`${t.offsetWidth}px`:t.style.maxHeight=`${t.offsetHeight}px`,t.offsetWidth}function r(t){e.width?t.style.maxWidth=`0`:t.style.maxHeight=`0`,t.offsetWidth;let{onLeave:n}=e;n&&n()}function i(t){e.width?t.style.maxWidth=``:t.style.maxHeight=``;let{onAfterLeave:n}=e;n&&n()}function a(t){if(t.style.transition=`none`,e.width){let e=t.offsetWidth;t.style.maxWidth=`0`,t.offsetWidth,t.style.transition=``,t.style.maxWidth=`${e}px`}else if(e.reverse)t.style.maxHeight=`${t.offsetHeight}px`,t.offsetHeight,t.style.transition=``,t.style.maxHeight=`0`;else{let e=t.offsetHeight;t.style.maxHeight=`0`,t.offsetWidth,t.style.transition=``,t.style.maxHeight=`${e}px`}t.offsetWidth}function c(t){e.width?t.style.maxWidth=``:e.reverse||(t.style.maxHeight=``),e.onAfterEnter?.()}return()=>{let{group:g,width:p,appear:l,mode:s}=e,d=g?T:w,E={name:p?`fade-in-width-expand-transition`:`fade-in-height-expand-transition`,appear:l,onEnter:a,onAfterEnter:c,onBeforeLeave:n,onLeave:r,onAfterLeave:i};return g||(E.mode=s),k(d,E,t)}}}),{cubicBezierEaseInOut:q}=p,J=t(`base-wave`,`
 position: absolute;
 left: 0;
 right: 0;
 top: 0;
 bottom: 0;
 border-radius: inherit;
`),m=K({name:`BaseWave`,props:{clsPrefix:{type:String,required:!0}},setup(e){I(`-base-wave`,J,W(e,`clsPrefix`));let t=H(null),n=H(!1),r=null;return S(()=>{r!==null&&window.clearTimeout(r)}),{active:n,selfRef:t,play(){r!==null&&(window.clearTimeout(r),n.value=!1,r=null),Q(()=>{t.value?.offsetHeight,n.value=!0,r=window.setTimeout(()=>{n.value=!1,r=null},1e3)})}}},render(){let{clsPrefix:e}=this;return R(),V(`div`,{ref:`selfRef`,"aria-hidden":!0,class:M([`${e}-base-wave`,this.active&&`${e}-base-wave--active`])},null,2)}});function X(e){return c(e,[255,255,255,.16])}function y(e){return c(e,[0,0,0,.12])}var u=g(`n-button-group`),te=i([t(`button`,`
 margin: 0;
 font-weight: var(--n-font-weight);
 line-height: 1;
 font-family: inherit;
 padding: var(--n-padding);
 height: var(--n-height);
 font-size: var(--n-font-size);
 border-radius: var(--n-border-radius);
 color: var(--n-text-color);
 background-color: var(--n-color);
 width: var(--n-width);
 white-space: nowrap;
 outline: none;
 position: relative;
 z-index: auto;
 border: none;
 display: inline-flex;
 flex-wrap: nowrap;
 flex-shrink: 0;
 align-items: center;
 justify-content: center;
 user-select: none;
 -webkit-user-select: none;
 text-align: center;
 cursor: pointer;
 text-decoration: none;
 transition:
 color .3s var(--n-bezier),
 background-color .3s var(--n-bezier),
 opacity .3s var(--n-bezier),
 border-color .3s var(--n-bezier);
 `,[r(`color`,[e(`border`,{borderColor:`var(--n-border-color)`}),r(`disabled`,[e(`border`,{borderColor:`var(--n-border-color-disabled)`})]),n(`disabled`,[i(`&:focus`,[e(`state-border`,{borderColor:`var(--n-border-color-focus)`})]),i(`&:hover`,[e(`state-border`,{borderColor:`var(--n-border-color-hover)`})]),i(`&:active`,[e(`state-border`,{borderColor:`var(--n-border-color-pressed)`})]),r(`pressed`,[e(`state-border`,{borderColor:`var(--n-border-color-pressed)`})])])]),r(`disabled`,{backgroundColor:`var(--n-color-disabled)`,color:`var(--n-text-color-disabled)`},[e(`border`,{border:`var(--n-border-disabled)`})]),n(`disabled`,[i(`&:focus`,{backgroundColor:`var(--n-color-focus)`,color:`var(--n-text-color-focus)`},[e(`state-border`,{border:`var(--n-border-focus)`})]),i(`&:hover`,{backgroundColor:`var(--n-color-hover)`,color:`var(--n-text-color-hover)`},[e(`state-border`,{border:`var(--n-border-hover)`})]),i(`&:active`,{backgroundColor:`var(--n-color-pressed)`,color:`var(--n-text-color-pressed)`},[e(`state-border`,{border:`var(--n-border-pressed)`})]),r(`pressed`,{backgroundColor:`var(--n-color-pressed)`,color:`var(--n-text-color-pressed)`},[e(`state-border`,{border:`var(--n-border-pressed)`})])]),r(`loading`,`cursor: wait;`),t(`base-wave`,`
 pointer-events: none;
 top: 0;
 right: 0;
 bottom: 0;
 left: 0;
 animation-iteration-count: 1;
 animation-duration: var(--n-ripple-duration);
 animation-timing-function: var(--n-bezier-ease-out), var(--n-bezier-ease-out);
 `,[r(`active`,{zIndex:1,animationName:`button-wave-spread, button-wave-opacity`})]),f&&`MozBoxSizing`in document.createElement(`div`).style?i(`&::moz-focus-inner`,{border:0}):null,e(`border, state-border`,`
 position: absolute;
 left: 0;
 top: 0;
 right: 0;
 bottom: 0;
 border-radius: inherit;
 transition: border-color .3s var(--n-bezier);
 pointer-events: none;
 `),e(`border`,`
 border: var(--n-border);
 `),e(`state-border`,`
 border: var(--n-border);
 border-color: #0000;
 z-index: 1;
 `),e(`icon`,`
 margin: var(--n-icon-margin);
 margin-left: 0;
 height: var(--n-icon-size);
 width: var(--n-icon-size);
 max-width: var(--n-icon-size);
 font-size: var(--n-icon-size);
 position: relative;
 flex-shrink: 0;
 `,[t(`icon-slot`,`
 height: var(--n-icon-size);
 width: var(--n-icon-size);
 position: absolute;
 left: 0;
 top: 50%;
 transform: translateY(-50%);
 display: flex;
 align-items: center;
 justify-content: center;
 `,[v({top:`50%`,originalTransform:`translateY(-50%)`})]),function({duration:e=`.2s`,delay:t=`.1s`}={}){return[i(`&.fade-in-width-expand-transition-leave-from, &.fade-in-width-expand-transition-enter-to`,{opacity:1}),i(`&.fade-in-width-expand-transition-leave-to, &.fade-in-width-expand-transition-enter-from`,`
 opacity: 0!important;
 margin-left: 0!important;
 margin-right: 0!important;
 `),i(`&.fade-in-width-expand-transition-leave-active`,`
 overflow: hidden;
 transition:
 opacity ${e} ${q},
 max-width ${e} ${q} ${t},
 margin-left ${e} ${q} ${t},
 margin-right ${e} ${q} ${t};
 `),i(`&.fade-in-width-expand-transition-enter-active`,`
 overflow: hidden;
 transition:
 opacity ${e} ${q} ${t},
 max-width ${e} ${q},
 margin-left ${e} ${q},
 margin-right ${e} ${q};
 `)]}()]),e(`content`,`
 display: flex;
 align-items: center;
 flex-wrap: nowrap;
 min-width: 0;
 `,[i(`~`,[e(`icon`,{margin:`var(--n-icon-margin)`,marginRight:0})])]),r(`block`,`
 display: flex;
 width: 100%;
 `),r(`dashed`,[e(`border, state-border`,{borderStyle:`dashed !important`})]),r(`disabled`,{cursor:`not-allowed`,opacity:`var(--n-opacity-disabled)`})]),i(`@keyframes button-wave-spread`,{from:{boxShadow:`0 0 0.5px 0 var(--n-ripple-color)`},to:{boxShadow:`0 0 0.5px 4.5px var(--n-ripple-color)`}}),i(`@keyframes button-wave-opacity`,{from:{opacity:`var(--n-wave-opacity)`},to:{opacity:0}})]),ne={...l.props,color:String,textColor:String,text:Boolean,block:Boolean,loading:Boolean,disabled:Boolean,circle:Boolean,size:String,ghost:Boolean,round:Boolean,secondary:Boolean,tertiary:Boolean,quaternary:Boolean,strong:Boolean,focusable:{type:Boolean,default:!0},keyboard:{type:Boolean,default:!0},tag:{type:String,default:`button`},type:{type:String,default:`default`},dashed:Boolean,renderIcon:Function,iconPlacement:{type:String,default:`left`},attrType:{type:String,default:`button`},bordered:{type:Boolean,default:!0},onClick:[Function,Array],nativeFocusBehavior:{type:Boolean,default:!P},spinProps:Object},$=K({name:`Button`,props:ne,slots:Object,setup(e){let t=H(null),n=H(null),r=H(!1),i=d(()=>!e.quaternary&&!e.tertiary&&!e.secondary&&!e.text&&(!e.color||e.ghost||e.dashed)&&e.bordered),c=Y(u,{}),{inlineThemeDisabled:g,mergedClsPrefixRef:p,mergedRtlRef:F,mergedComponentPropsRef:I}=L(e),{mergedSizeRef:M}=U({},{defaultSize:`medium`,mergedSize:t=>{let{size:n}=e;if(n)return n;let{size:r}=c;if(r)return r;let{mergedSize:i}=t||{};return i?i.value:I?.value?.Button?.size||`medium`}}),_=j(()=>e.focusable&&!e.disabled),v=n=>{_.value||n.preventDefault(),e.nativeFocusBehavior||(n.preventDefault(),e.disabled||_.value&&t.value?.focus({preventScroll:!0}))},b=t=>{if(!e.disabled&&!e.loading){let{onClick:r}=e;r&&x(r,t),e.text||n.value?.play()}},f=t=>{if(t.key===`Enter`){if(!e.keyboard)return;r.value=!1}},o=t=>{if(t.key===`Enter`){if(!e.keyboard||e.loading){t.preventDefault();return}r.value=!0}},C=()=>{r.value=!1},P=l(`Button`,`-button`,te,O,e,p),D=h(`Button`,F,p),G=j(()=>{let{common:{cubicBezierEaseInOut:t,cubicBezierEaseOut:n},self:r}=P.value,{rippleDuration:i,opacityDisabled:c,fontWeight:g,fontWeightStrong:p}=r,l=M.value,{dashed:d,type:E,ghost:F,text:I,color:L,round:_,circle:v,textColor:b,secondary:h,tertiary:f,quaternary:o,strong:C}=e,U={"--n-font-weight":C?p:g},x={"--n-color":`initial`,"--n-color-hover":`initial`,"--n-color-pressed":`initial`,"--n-color-focus":`initial`,"--n-color-disabled":`initial`,"--n-ripple-color":`initial`,"--n-text-color":`initial`,"--n-text-color-hover":`initial`,"--n-text-color-pressed":`initial`,"--n-text-color-focus":`initial`,"--n-text-color-disabled":`initial`},D=E===`tertiary`,G=E==="default",k=D?`default`:E;if(I){let e=b||L;x={"--n-color":`#0000`,"--n-color-hover":`#0000`,"--n-color-pressed":`#0000`,"--n-color-focus":`#0000`,"--n-color-disabled":`#0000`,"--n-ripple-color":`#0000`,"--n-text-color":e||r[a(`textColorText`,k)],"--n-text-color-hover":e?X(e):r[a(`textColorTextHover`,k)],"--n-text-color-pressed":e?y(e):r[a(`textColorTextPressed`,k)],"--n-text-color-focus":e?X(e):r[a(`textColorTextHover`,k)],"--n-text-color-disabled":e||r[a(`textColorTextDisabled`,k)]}}else if(F||d){let e=b||L;x={"--n-color":`#0000`,"--n-color-hover":`#0000`,"--n-color-pressed":`#0000`,"--n-color-focus":`#0000`,"--n-color-disabled":`#0000`,"--n-ripple-color":L||r[a(`rippleColor`,k)],"--n-text-color":e||r[a(`textColorGhost`,k)],"--n-text-color-hover":e?X(e):r[a(`textColorGhostHover`,k)],"--n-text-color-pressed":e?y(e):r[a(`textColorGhostPressed`,k)],"--n-text-color-focus":e?X(e):r[a(`textColorGhostHover`,k)],"--n-text-color-disabled":e||r[a(`textColorGhostDisabled`,k)]}}else if(h){let e=G?r.textColor:D?r.textColorTertiary:r[a(`color`,k)],t=L||e,n=E!=="default"&&E!==`tertiary`;x={"--n-color":n?s(t,{alpha:Number(r.colorOpacitySecondary)}):r.colorSecondary,"--n-color-hover":n?s(t,{alpha:Number(r.colorOpacitySecondaryHover)}):r.colorSecondaryHover,"--n-color-pressed":n?s(t,{alpha:Number(r.colorOpacitySecondaryPressed)}):r.colorSecondaryPressed,"--n-color-focus":n?s(t,{alpha:Number(r.colorOpacitySecondaryHover)}):r.colorSecondaryHover,"--n-color-disabled":r.colorSecondary,"--n-ripple-color":`#0000`,"--n-text-color":t,"--n-text-color-hover":t,"--n-text-color-pressed":t,"--n-text-color-focus":t,"--n-text-color-disabled":t}}else if(f||o){let e=G?r.textColor:D?r.textColorTertiary:r[a(`color`,k)],t=L||e;f?(x[`--n-color`]=r.colorTertiary,x[`--n-color-hover`]=r.colorTertiaryHover,x[`--n-color-pressed`]=r.colorTertiaryPressed,x[`--n-color-focus`]=r.colorSecondaryHover,x[`--n-color-disabled`]=r.colorTertiary):(x[`--n-color`]=r.colorQuaternary,x[`--n-color-hover`]=r.colorQuaternaryHover,x[`--n-color-pressed`]=r.colorQuaternaryPressed,x[`--n-color-focus`]=r.colorQuaternaryHover,x[`--n-color-disabled`]=r.colorQuaternary),x[`--n-ripple-color`]=`#0000`,x[`--n-text-color`]=t,x[`--n-text-color-hover`]=t,x[`--n-text-color-pressed`]=t,x[`--n-text-color-focus`]=t,x[`--n-text-color-disabled`]=t}else x={"--n-color":L||r[a(`color`,k)],"--n-color-hover":L?X(L):r[a(`colorHover`,k)],"--n-color-pressed":L?y(L):r[a(`colorPressed`,k)],"--n-color-focus":L?X(L):r[a(`colorFocus`,k)],"--n-color-disabled":L||r[a(`colorDisabled`,k)],"--n-ripple-color":L||r[a(`rippleColor`,k)],"--n-text-color":b||(L?r.textColorPrimary:D?r.textColorTertiary:r[a(`textColor`,k)]),"--n-text-color-hover":b||(L?r.textColorHoverPrimary:r[a(`textColorHover`,k)]),"--n-text-color-pressed":b||(L?r.textColorPressedPrimary:r[a(`textColorPressed`,k)]),"--n-text-color-focus":b||(L?r.textColorFocusPrimary:r[a(`textColorFocus`,k)]),"--n-text-color-disabled":b||(L?r.textColorDisabledPrimary:r[a(`textColorDisabled`,k)])};let K={"--n-border":`initial`,"--n-border-hover":`initial`,"--n-border-pressed":`initial`,"--n-border-focus":`initial`,"--n-border-disabled":`initial`};K=I?{"--n-border":`none`,"--n-border-hover":`none`,"--n-border-pressed":`none`,"--n-border-focus":`none`,"--n-border-disabled":`none`}:{"--n-border":r[a(`border`,k)],"--n-border-hover":r[a(`borderHover`,k)],"--n-border-pressed":r[a(`borderPressed`,k)],"--n-border-focus":r[a(`borderFocus`,k)],"--n-border-disabled":r[a(`borderDisabled`,k)]};let{[a(`height`,l)]:j,[a(`fontSize`,l)]:N,[a(`padding`,l)]:Q,[a(`paddingRound`,l)]:T,[a(`iconSize`,l)]:V,[a(`borderRadius`,l)]:Y,[a(`iconMargin`,l)]:Z,waveOpacity:R}=r,W={"--n-width":v&&!I?j:`initial`,"--n-height":I?`initial`:j,"--n-font-size":N,"--n-padding":v||I?`initial`:_?T:Q,"--n-icon-size":V,"--n-icon-margin":Z,"--n-border-radius":I?`initial`:v||_?j:Y};return{"--n-bezier":t,"--n-bezier-ease-out":n,"--n-ripple-duration":i,"--n-opacity-disabled":c,"--n-wave-opacity":R,...U,...x,...K,...W}}),k=g?E(`button`,j(()=>{let t=``,{dashed:n,type:r,ghost:i,text:a,color:c,round:g,circle:p,textColor:l,secondary:s,tertiary:d,quaternary:E,strong:F}=e;n&&(t+=`a`),i&&(t+=`b`),a&&(t+=`c`),g&&(t+=`d`),p&&(t+=`e`),s&&(t+=`f`),d&&(t+=`g`),E&&(t+=`h`),F&&(t+=`i`),c&&(t+=`j${A(c)}`),l&&(t+=`k${A(l)}`);let{value:I}=M;return t+=`l${I[0]}`,t+=`m${r[0]}`}),G,e):void 0;return{selfElRef:t,waveElRef:n,mergedClsPrefix:p,mergedFocusable:_,mergedSize:M,showBorder:i,enterPressed:r,rtlEnabled:D,handleMousedown:v,handleKeydown:o,handleBlur:C,handleKeyup:f,handleClick:b,customColorCssVars:j(()=>{let{color:t}=e;if(!t)return null;let n=X(t);return{"--n-border-color":t,"--n-border-color-hover":n,"--n-border-color-pressed":y(t),"--n-border-color-focus":n,"--n-border-color-disabled":t}}),cssVars:g?void 0:G,themeClass:k?.themeClass,onRender:k?.onRender}},render(){let{mergedClsPrefix:e,tag:t,onRender:n}=this;n?.();let r=b(this.$slots.default,t=>t&&(R(),V(`span`,{class:M(`${e}-button__content`)},[F(()=>t)],2)));return R(),z(t,{ref:`selfElRef`,class:M([this.themeClass,`${e}-button`,`${e}-button--${this.type}-type`,`${e}-button--${this.mergedSize}-type`,this.rtlEnabled&&`${e}-button--rtl`,this.disabled&&`${e}-button--disabled`,this.block&&`${e}-button--block`,this.enterPressed&&`${e}-button--pressed`,!this.text&&this.dashed&&`${e}-button--dashed`,this.color&&`${e}-button--color`,this.secondary&&`${e}-button--secondary`,this.loading&&`${e}-button--loading`,this.ghost&&`${e}-button--ghost`]),tabindex:this.mergedFocusable?0:-1,type:this.attrType,style:D(this.cssVars),disabled:this.disabled,onClick:this.handleClick,onBlur:this.handleBlur,onMousedown:this.handleMousedown,onKeyup:this.handleKeyup,onKeydown:this.handleKeydown},{default:B(()=>[F(()=>this.iconPlacement===`right`&&r),G(ee,{width:!0},{default:()=>b(this.$slots.icon,t=>(this.loading||this.renderIcon||t)&&(R(),V(`span`,{class:M(`${e}-button__icon`),style:D({margin:_(this.$slots.default)?`0`:``})},[G(o,null,{default:()=>this.loading?(R(),z(C,Z({clsPrefix:e,key:`loading`,class:`${e}-icon-slot`,strokeWidth:20},this.spinProps),null,16,[`clsPrefix`,`class`])):(R(),V(`div`,{key:`icon`,class:M(`${e}-icon-slot`),role:`none`},[this.renderIcon?(R(),V(N,{key:0},[F(()=>this.renderIcon())],64)):(R(),V(N,{key:1},[F(()=>t)],64))],2))},1024)],6)))},1024),F(()=>this.iconPlacement===`left`&&r),this.text?F(()=>null):(R(),z(m,{key:0,ref:`waveElRef`,clsPrefix:e},null,8,[`clsPrefix`])),this.showBorder?(R(),V(`div`,{key:2,"aria-hidden":!0,class:M(`${e}-button__border`),style:D(this.customColorCssVars)},null,6)):F(()=>null),this.showBorder?(R(),V(`div`,{key:4,"aria-hidden":!0,class:M(`${e}-button__state-border`),style:D(this.customColorCssVars)},null,6)):F(()=>null)]),_:2},1032,[`class`,`tabindex`,`type`,`style`,`disabled`,`onClick`,`onBlur`,`onMousedown`,`onKeyup`,`onKeydown`])}}),re=$;export{re as n,A as r,$ as t};