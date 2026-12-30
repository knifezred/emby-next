import{$,B as F,C as et,H,I as i,K as a,L as o,M as s,O,R as l,St as u,U,W as e,Y,at as m,bt as x,c,d,dt as v,ft as y,gt as b,h,it as N,lt as C,n as A,p as ee,q as te,rt as T,s as E,tt as D,u as ne,ut as G,vt as k,w,xt as j,y as re,yt as M,z}from"./index-CoceY_F1.js";import{a as ie,i as P,n as ae,o as oe,r as se,t as ce}from"./DataTable-BEs2jhX2.js";import{C as le,E as t,G as ue,J,O as L,R,S,W,Y as V,Z,at as _,c as de,ct as B,g,l as n,nt as tt,p as nt,st as K,t as rt,ut,v as at,x as ot,z as st}from"./event-BqpDevFl.js";import{n as ct,t as lt}from"./use-is-composing-A3HzBjVY.js";import{$ as it,J as r,X,Z as p,a as I,h as Q,q,y as dt}from"./light-C9cO1Y32.js";import{n as en,r as tn}from"./light-D6rjYrsk.js";var nn=[`onMouseenter`,`onMouseleave`,`onMousedown`],rn={key:1,role:`none`},an=e({name:`NDrawerContent`,inheritAttrs:!1,props:{blockScroll:Boolean,show:{type:Boolean,default:void 0},displayDirective:{type:String,required:!0},placement:{type:String,required:!0},contentClass:String,contentStyle:[Object,String],nativeScrollbar:{type:Boolean,required:!0},scrollbarProps:Object,trapFocus:{type:Boolean,default:!0},autoFocus:{type:Boolean,default:!0},showMask:{type:[Boolean,String],required:!0},maxWidth:Number,maxHeight:Number,minWidth:Number,minHeight:Number,resizable:Boolean,onClickoutside:Function,onAfterLeave:Function,onAfterEnter:Function,onEsc:Function},setup(e){let t=b(!!e.show),n=b(null),r=te(V),a=0,o=``,s=null,l=b(!1),u=b(!1),U=i(()=>e.placement===`top`||e.placement===`bottom`),{mergedClsPrefixRef:Y,mergedRtlRef:m}=ut(e),x=L(`Drawer`,m,Y),c=D,d=e=>{u.value=!0,a=U.value?e.clientY:e.clientX,o=document.body.style.cursor,document.body.style.cursor=U.value?`ns-resize`:`ew-resize`,document.body.addEventListener(`mousemove`,E),document.body.addEventListener(`mouseleave`,c),document.body.addEventListener(`mouseup`,D)},v=()=>{s!==null&&(window.clearTimeout(s),s=null),u.value?l.value=!0:s=window.setTimeout(()=>{l.value=!0},300)},y=()=>{s!==null&&(window.clearTimeout(s),s=null),l.value=!1},{doUpdateHeight:h,doUpdateWidth:A}=r,ee=t=>{let{maxWidth:n}=e;if(n&&t>n)return n;let{minWidth:r}=e;return r&&t<r?r:t},T=t=>{let{maxHeight:n}=e;if(n&&t>n)return n;let{minHeight:r}=e;return r&&t<r?r:t};function E(t){if(u.value){if(U.value){let r=n.value?.offsetHeight||0,i=a-t.clientY;r+=e.placement===`bottom`?i:-i,r=T(r),h(r),a=t.clientY}else{let r=n.value?.offsetWidth||0,i=a-t.clientX;r+=e.placement===`right`?i:-i,r=ee(r),A(r),a=t.clientX}}}function D(){u.value&&(a=0,u.value=!1,document.body.style.cursor=o,document.body.removeEventListener(`mousemove`,E),document.body.removeEventListener(`mouseup`,D),document.body.removeEventListener(`mouseleave`,c))}G(()=>{e.show&&(t.value=!0)}),C(()=>e.show,e=>{e||D()}),$(()=>{D()});let ne=i(()=>{let{show:t}=e,n=[[O,t]];return e.showMask||n.push([le,e.onClickoutside,void 0,{capture:!0}]),n});return ct(i(()=>e.blockScroll&&t.value)),N(J,n),N(W,null),N(ue,null),{bodyRef:n,rtlEnabled:x,mergedClsPrefix:r.mergedClsPrefixRef,isMounted:r.isMountedRef,mergedTheme:r.mergedThemeRef,displayed:t,transitionName:i(()=>({right:`slide-in-from-right-transition`,left:`slide-in-from-left-transition`,top:`slide-in-from-top-transition`,bottom:`slide-in-from-bottom-transition`})[e.placement]),handleAfterLeave:function(){t.value=!1,e.onAfterLeave?.()},bodyDirectives:ne,handleMousedownResizeTrigger:d,handleMouseenterResizeTrigger:v,handleMouseleaveResizeTrigger:y,isDragging:u,isHoverOnResizeTrigger:l}},render(){let{$slots:e,mergedClsPrefix:t}=this;return this.displayDirective===`show`||this.displayed||this.show?y((T(),F(`div`,rn,[(T(),l(at,{disabled:!this.showMask||!this.trapFocus,active:this.show,autoFocus:this.autoFocus,onEsc:this.onEsc},{default:()=>(T(),l(w,{name:this.transitionName,appear:this.isMounted,onAfterEnter:this.onAfterEnter,onAfterLeave:this.handleAfterLeave},{default:()=>y(a(`div`,Y(this.$attrs,{role:`dialog`,ref:`bodyRef`,"aria-modal":`true`,class:[`${t}-drawer`,this.rtlEnabled&&`${t}-drawer--rtl`,`${t}-drawer--${this.placement}-placement`,this.isDragging&&`${t}-drawer--unselectable`,this.nativeScrollbar&&`${t}-drawer--native-scrollbar`]}),[this.resizable?(T(),F(`div`,{key:2,class:_([`${t}-drawer__resize-trigger`,(this.isDragging||this.isHoverOnResizeTrigger)&&`${t}-drawer__resize-trigger--hover`]),onMouseenter:this.handleMouseenterResizeTrigger,onMouseleave:this.handleMouseleaveResizeTrigger,onMousedown:this.handleMousedownResizeTrigger},null,42,nn)):null,this.nativeScrollbar?(T(),F(`div`,{key:3,class:_([`${t}-drawer-content-wrapper`,this.contentClass]),style:j(this.contentStyle),role:`none`},[B(()=>e.default?.())],6)):(T(),l(g,Y({key:4},this.scrollbarProps,{contentStyle:this.contentStyle,contentClass:[`${t}-drawer-content-wrapper`,this.contentClass],theme:this.mergedTheme.peers.Scrollbar,themeOverrides:this.mergedTheme.peerOverrides.Scrollbar}),K(e),1040,[`contentStyle`,`contentClass`,`theme`,`themeOverrides`]))]),this.bodyDirectives)},1032,[`name`,`appear`,`onAfterEnter`,`onAfterLeave`]))},1032,[`disabled`,`active`,`autoFocus`,`onEsc`]))])),[[O,this.displayDirective===`if`||this.displayed||this.show]]):null}}),{cubicBezierEaseIn:on,cubicBezierEaseOut:sn}=Q,{cubicBezierEaseIn:cn,cubicBezierEaseOut:ln}=Q,{cubicBezierEaseIn:un,cubicBezierEaseOut:dn}=Q,{cubicBezierEaseIn:er,cubicBezierEaseOut:tr}=Q,nr=q([r(`drawer`,`
 word-break: break-word;
 line-height: var(--n-line-height);
 position: absolute;
 pointer-events: all;
 box-shadow: var(--n-box-shadow);
 transition:
 background-color .3s var(--n-bezier),
 color .3s var(--n-bezier);
 background-color: var(--n-color);
 color: var(--n-text-color);
 box-sizing: border-box;
 `,[function({duration:e=`0.3s`,leaveDuration:t=`0.2s`,name:n=`slide-in-from-right`}={}){return[q(`&.${n}-transition-leave-active`,{transition:`transform ${t} ${un}`}),q(`&.${n}-transition-enter-active`,{transition:`transform ${e} ${dn}`}),q(`&.${n}-transition-enter-to`,{transform:`translateX(0)`}),q(`&.${n}-transition-enter-from`,{transform:`translateX(100%)`}),q(`&.${n}-transition-leave-from`,{transform:`translateX(0)`}),q(`&.${n}-transition-leave-to`,{transform:`translateX(100%)`})]}(),function({duration:e=`0.3s`,leaveDuration:t=`0.2s`,name:n=`slide-in-from-left`}={}){return[q(`&.${n}-transition-leave-active`,{transition:`transform ${t} ${cn}`}),q(`&.${n}-transition-enter-active`,{transition:`transform ${e} ${ln}`}),q(`&.${n}-transition-enter-to`,{transform:`translateX(0)`}),q(`&.${n}-transition-enter-from`,{transform:`translateX(-100%)`}),q(`&.${n}-transition-leave-from`,{transform:`translateX(0)`}),q(`&.${n}-transition-leave-to`,{transform:`translateX(-100%)`})]}(),function({duration:e=`0.3s`,leaveDuration:t=`0.2s`,name:n=`slide-in-from-top`}={}){return[q(`&.${n}-transition-leave-active`,{transition:`transform ${t} ${er}`}),q(`&.${n}-transition-enter-active`,{transition:`transform ${e} ${tr}`}),q(`&.${n}-transition-enter-to`,{transform:`translateY(0)`}),q(`&.${n}-transition-enter-from`,{transform:`translateY(-100%)`}),q(`&.${n}-transition-leave-from`,{transform:`translateY(0)`}),q(`&.${n}-transition-leave-to`,{transform:`translateY(-100%)`})]}(),function({duration:e=`0.3s`,leaveDuration:t=`0.2s`,name:n=`slide-in-from-bottom`}={}){return[q(`&.${n}-transition-leave-active`,{transition:`transform ${t} ${on}`}),q(`&.${n}-transition-enter-active`,{transition:`transform ${e} ${sn}`}),q(`&.${n}-transition-enter-to`,{transform:`translateY(0)`}),q(`&.${n}-transition-enter-from`,{transform:`translateY(100%)`}),q(`&.${n}-transition-leave-from`,{transform:`translateY(0)`}),q(`&.${n}-transition-leave-to`,{transform:`translateY(100%)`})]}(),p(`unselectable`,`
 user-select: none; 
 -webkit-user-select: none;
 `),p(`native-scrollbar`,[r(`drawer-content-wrapper`,`
 overflow: auto;
 height: 100%;
 `)]),X(`resize-trigger`,`
 position: absolute;
 background-color: #0000;
 transition: background-color .3s var(--n-bezier);
 `,[p(`hover`,`
 background-color: var(--n-resize-trigger-color-hover);
 `)]),r(`drawer-content-wrapper`,`
 box-sizing: border-box;
 `),r(`drawer-content`,`
 height: 100%;
 display: flex;
 flex-direction: column;
 `,[p(`native-scrollbar`,[r(`drawer-body-content-wrapper`,`
 height: 100%;
 overflow: auto;
 `)]),r(`drawer-body`,`
 flex: 1 0 0;
 overflow: hidden;
 `),r(`drawer-body-content-wrapper`,`
 box-sizing: border-box;
 padding: var(--n-body-padding);
 `),r(`drawer-header`,`
 font-weight: var(--n-title-font-weight);
 line-height: 1;
 font-size: var(--n-title-font-size);
 color: var(--n-title-text-color);
 padding: var(--n-header-padding);
 transition: border .3s var(--n-bezier);
 border-bottom: 1px solid var(--n-divider-color);
 border-bottom: var(--n-header-border-bottom);
 display: flex;
 justify-content: space-between;
 align-items: center;
 `,[X(`main`,`
 flex: 1;
 `),X(`close`,`
 margin-left: 6px;
 transition:
 background-color .3s var(--n-bezier),
 color .3s var(--n-bezier);
 `)]),r(`drawer-footer`,`
 display: flex;
 justify-content: flex-end;
 border-top: var(--n-footer-border-top);
 transition: border .3s var(--n-bezier);
 padding: var(--n-footer-padding);
 `)]),p(`right-placement`,`
 top: 0;
 bottom: 0;
 right: 0;
 border-top-left-radius: var(--n-border-radius);
 border-bottom-left-radius: var(--n-border-radius);
 `,[X(`resize-trigger`,`
 width: 3px;
 height: 100%;
 top: 0;
 left: 0;
 transform: translateX(-1.5px);
 cursor: ew-resize;
 `)]),p(`left-placement`,`
 top: 0;
 bottom: 0;
 left: 0;
 border-top-right-radius: var(--n-border-radius);
 border-bottom-right-radius: var(--n-border-radius);
 `,[X(`resize-trigger`,`
 width: 3px;
 height: 100%;
 top: 0;
 right: 0;
 transform: translateX(1.5px);
 cursor: ew-resize;
 `)]),p(`top-placement`,`
 top: 0;
 left: 0;
 right: 0;
 border-bottom-left-radius: var(--n-border-radius);
 border-bottom-right-radius: var(--n-border-radius);
 `,[X(`resize-trigger`,`
 width: 100%;
 height: 3px;
 bottom: 0;
 left: 0;
 transform: translateY(1.5px);
 cursor: ns-resize;
 `)]),p(`bottom-placement`,`
 left: 0;
 bottom: 0;
 right: 0;
 border-top-left-radius: var(--n-border-radius);
 border-top-right-radius: var(--n-border-radius);
 `,[X(`resize-trigger`,`
 width: 100%;
 height: 3px;
 top: 0;
 left: 0;
 transform: translateY(-1.5px);
 cursor: ns-resize;
 `)])]),q(`body`,[q(`>`,[r(`drawer-container`,`
 position: fixed;
 `)])]),r(`drawer-container`,`
 position: relative;
 position: absolute;
 left: 0;
 right: 0;
 top: 0;
 bottom: 0;
 pointer-events: none;
 `,[q(`> *`,`
 pointer-events: all;
 `)]),r(`drawer-mask`,`
 background-color: rgba(0, 0, 0, .3);
 position: absolute;
 left: 0;
 right: 0;
 top: 0;
 bottom: 0;
 `,[p(`invisible`,`
 background-color: rgba(0, 0, 0, 0)
 `),t({enterDuration:`0.2s`,leaveDuration:`0.2s`,enterCubicBezier:`var(--n-bezier-in)`,leaveCubicBezier:`var(--n-bezier-out)`})])]),rr=[`onClick`],ir={...I.props,show:Boolean,width:[Number,String],height:[Number,String],placement:{type:String,default:`right`},maskClosable:{type:Boolean,default:!0},showMask:{type:[Boolean,String],default:!0},to:[String,Object],displayDirective:{type:String,default:`if`},nativeScrollbar:{type:Boolean,default:!0},zIndex:Number,onMaskClick:Function,scrollbarProps:Object,contentClass:String,contentStyle:[Object,String],trapFocus:{type:Boolean,default:!0},onEsc:Function,autoFocus:{type:Boolean,default:!0},closeOnEsc:{type:Boolean,default:!0},blockScroll:{type:Boolean,default:!0},maxWidth:Number,maxHeight:Number,minWidth:Number,minHeight:Number,resizable:Boolean,defaultWidth:{type:[Number,String],default:251},defaultHeight:{type:[Number,String],default:251},onUpdateWidth:[Function,Array],onUpdateHeight:[Function,Array],"onUpdate:width":[Function,Array],"onUpdate:height":[Function,Array],"onUpdate:show":[Function,Array],onUpdateShow:[Function,Array],onAfterEnter:Function,onAfterLeave:Function,drawerStyle:[String,Object],drawerClass:String,target:null,onShow:Function,onHide:Function},ar=e({name:`Drawer`,inheritAttrs:!1,props:ir,setup(e){let{mergedClsPrefixRef:t,namespaceRef:n,inlineThemeDisabled:r}=ut(e),a=st(),o=I(`Drawer`,`-drawer`,nr,tn,e,t),s=b(e.defaultWidth),O=b(e.defaultHeight),l=oe(k(e,`width`),s),u=oe(k(e,`height`),O),U=i(()=>{let{placement:t}=e;return t===`top`||t===`bottom`?``:P(l.value)}),$=i(()=>{let{placement:t}=e;return t===`left`||t===`right`?``:P(u.value)}),Y=t=>{let{onUpdateWidth:n,"onUpdate:width":r}=e;n&&R(n,t),r&&R(r,t),s.value=t},m=t=>{let{onUpdateHeight:n,"onUpdate:width":r}=e;n&&R(n,t),r&&R(r,t),O.value=t},x=i(()=>[{width:U.value,height:$.value},e.drawerStyle||``]);function c(t){let{onMaskClick:n,maskClosable:r}=e;r&&v(!1),n&&n(t)}let d=lt();function v(t){let{onHide:n,onUpdateShow:r,"onUpdate:show":i}=e;r&&R(r,t),i&&R(i,t),n&&!t&&R(n,t)}N(V,{isMountedRef:a,mergedThemeRef:o,mergedClsPrefixRef:t,doUpdateShow:v,doUpdateHeight:m,doUpdateWidth:Y});let y=i(()=>{let{common:{cubicBezierEaseInOut:e,cubicBezierEaseIn:t,cubicBezierEaseOut:n},self:{color:r,textColor:i,boxShadow:a,lineHeight:s,headerPadding:O,footerPadding:l,borderRadius:u,bodyPadding:U,titleFontSize:$,titleTextColor:Y,titleFontWeight:m,headerBorderBottom:x,footerBorderTop:c,closeIconColor:d,closeIconColorHover:v,closeIconColorPressed:y,closeColorHover:b,closeColorPressed:h,closeIconSize:N,closeSize:C,closeBorderRadius:A,resizableTriggerColorHover:ee}}=o.value;return{"--n-line-height":s,"--n-color":r,"--n-border-radius":u,"--n-text-color":i,"--n-box-shadow":a,"--n-bezier":e,"--n-bezier-out":n,"--n-bezier-in":t,"--n-header-padding":O,"--n-body-padding":U,"--n-footer-padding":l,"--n-title-text-color":Y,"--n-title-font-size":$,"--n-title-font-weight":m,"--n-header-border-bottom":x,"--n-footer-border-top":c,"--n-close-icon-color":d,"--n-close-icon-color-hover":v,"--n-close-icon-color-pressed":y,"--n-close-size":C,"--n-close-color-hover":b,"--n-close-color-pressed":h,"--n-close-icon-size":N,"--n-close-border-radius":A,"--n-resize-trigger-color-hover":ee}}),h=r?Z(`drawer`,void 0,y,e):void 0;return{mergedClsPrefix:t,namespace:n,mergedBodyStyle:x,handleOutsideClick:function(e){c(e)},handleMaskClick:c,handleEsc:function(t){e.onEsc?.(),e.show&&e.closeOnEsc&&rt(t)&&(d.value||v(!1))},mergedTheme:o,cssVars:r?void 0:y,themeClass:h?.themeClass,onRender:h?.onRender,isMounted:a}},render(){let{mergedClsPrefix:e}=this;return T(),l(ot,{to:this.to,show:this.show},{default:()=>(this.onRender?.(),y((T(),F(`div`,{class:_([`${e}-drawer-container`,this.namespace,this.themeClass]),style:j(this.cssVars),role:`none`},[this.showMask?(T(),l(w,{key:0,name:`fade-in-transition`,appear:this.isMounted},{default:()=>this.show?(T(),F(`div`,{key:1,"aria-hidden":!0,class:_([`${e}-drawer-mask`,this.showMask===`transparent`&&`${e}-drawer-mask--invisible`]),onClick:this.handleMaskClick},null,10,rr)):null},1032,[`appear`])):B(()=>null),(T(),l(an,Y(this.$attrs,{class:[this.drawerClass,this.$attrs.class],style:[this.mergedBodyStyle,this.$attrs.style],blockScroll:this.blockScroll,contentStyle:this.contentStyle,contentClass:this.contentClass,placement:this.placement,scrollbarProps:this.scrollbarProps,show:this.show,displayDirective:this.displayDirective,nativeScrollbar:this.nativeScrollbar,onAfterEnter:this.onAfterEnter,onAfterLeave:this.onAfterLeave,trapFocus:this.trapFocus,autoFocus:this.autoFocus,resizable:this.resizable,maxHeight:this.maxHeight,minHeight:this.minHeight,maxWidth:this.maxWidth,minWidth:this.minWidth,showMask:this.showMask,onEsc:this.handleEsc,onClickoutside:this.handleOutsideClick}),K(this.$slots),1040,[`class`,`style`,`blockScroll`,`contentStyle`,`contentClass`,`placement`,`scrollbarProps`,`show`,`displayDirective`,`nativeScrollbar`,`onAfterEnter`,`onAfterLeave`,`trapFocus`,`autoFocus`,`resizable`,`maxHeight`,`minHeight`,`maxWidth`,`minWidth`,`showMask`,`onEsc`,`onClickoutside`]))],6)),[[S,{zIndex:this.zIndex,enabled:this.show}]]))},1032,[`to`,`show`])}}),or=e({name:`DrawerContent`,props:{title:String,headerClass:String,headerStyle:[Object,String],footerClass:String,footerStyle:[Object,String],bodyClass:String,bodyStyle:[Object,String],bodyContentClass:String,bodyContentStyle:[Object,String],nativeScrollbar:{type:Boolean,default:!0},scrollbarProps:Object,closable:Boolean},slots:Object,setup(){let e=te(V,null);e||dt(`drawer-content`,"`n-drawer-content` must be placed inside `n-drawer`.");let{doUpdateShow:t}=e;return{handleCloseClick:function(){t(!1)},mergedTheme:e.mergedThemeRef,mergedClsPrefix:e.mergedClsPrefixRef}},render(){let{title:e,mergedClsPrefix:t,nativeScrollbar:n,mergedTheme:r,bodyClass:i,bodyStyle:a,bodyContentClass:O,bodyContentStyle:u,headerClass:U,headerStyle:$,footerClass:m,footerStyle:x,scrollbarProps:c,closable:d,$slots:v}=this;return T(),F(`div`,{role:`none`,class:_([`${t}-drawer-content`,n&&`${t}-drawer-content--native-scrollbar`])},[v.header||e||d?(T(),F(`div`,{key:0,class:_([`${t}-drawer-header`,U]),style:j($),role:`none`},[o(`div`,{class:_(`${t}-drawer-header__main`),role:`heading`,"aria-level":`1`},[v.header===void 0?(T(),F(s,{key:1},[B(()=>e)],64)):(T(),F(s,{key:0},[B(()=>v.header())],64))],2),B(()=>d&&(T(),l(nt,{onClick:this.handleCloseClick,clsPrefix:t,class:_(`${t}-drawer-header__close`),absolute:!0},null,8,[`onClick`,`clsPrefix`,`class`])))],6)):B(()=>null),n?(T(),F(`div`,{key:2,class:_([`${t}-drawer-body`,i]),style:j(a),role:`none`},[o(`div`,{class:_([`${t}-drawer-body-content-wrapper`,O]),style:j(u),role:`none`},[B(()=>v.default?.())],6)],6)):(T(),l(g,Y({key:3,themeOverrides:r.peerOverrides.Scrollbar,theme:r.peers.Scrollbar},c,{class:`${t}-drawer-body`,contentClass:[`${t}-drawer-body-content-wrapper`,O],contentStyle:u}),K(v),1040,[`themeOverrides`,`theme`,`class`,`contentClass`,`contentStyle`])),v.footer?(T(),F(`div`,{key:4,class:_([`${t}-drawer-footer`,m]),style:j(x),role:`none`},[B(()=>v.footer())],6)):B(()=>null)],2)}}),sr=q([q(`@keyframes spin-rotate`,`
 from {
 transform: rotate(0);
 }
 to {
 transform: rotate(360deg);
 }
 `),r(`spin-container`,`
 position: relative;
 `,[r(`spin-body`,`
 position: absolute;
 top: 50%;
 left: 50%;
 transform: translateX(-50%) translateY(-50%);
 `,[t()])]),r(`spin-body`,`
 display: inline-flex;
 align-items: center;
 justify-content: center;
 flex-direction: column;
 `),r(`spin`,`
 display: inline-flex;
 height: var(--n-size);
 width: var(--n-size);
 font-size: var(--n-size);
 color: var(--n-color);
 `,[p(`rotate`,`
 animation: spin-rotate 2s linear infinite;
 `)]),r(`spin-description`,`
 display: inline-block;
 font-size: var(--n-font-size);
 color: var(--n-text-color);
 transition: color .3s var(--n-bezier);
 margin-top: 8px;
 `),r(`spin-content`,`
 opacity: 1;
 transition: opacity .3s var(--n-bezier);
 pointer-events: all;
 `,[p(`spinning`,`
 user-select: none;
 -webkit-user-select: none;
 pointer-events: none;
 opacity: var(--n-opacity-spinning);
 `)])]),cr={small:20,medium:18,large:16},lr={...I.props,contentClass:String,contentStyle:[Object,String],description:String,size:{type:[String,Number],default:`medium`},show:{type:Boolean,default:!0},rotate:{type:Boolean,default:!0},spinning:{type:Boolean,validator:()=>!0,default:void 0},delay:Number,...n,strokeWidth:Number},ur=e({name:`Spin`,props:lr,slots:Object,setup(e){let{mergedClsPrefixRef:t,inlineThemeDisabled:n}=ut(e),r=I(`Spin`,`-spin`,sr,en,e,t),a=i(()=>{let{size:t}=e,{common:{cubicBezierEaseInOut:n},self:i}=r.value,{opacitySpinning:a,color:o,textColor:s}=i;return{"--n-bezier":n,"--n-opacity-spinning":a,"--n-size":typeof t==`number`?tt(t):i[it(`size`,t)],"--n-color":o,"--n-text-color":s}}),o=n?Z(`spin`,i(()=>{let{size:t}=e;return typeof t==`number`?String(t):t[0]}),a,e):void 0,s=ie(e,[`spinning`,`show`]),O=b(!1);return G(t=>{let n;if(s.value){let{delay:r}=e;if(r){n=window.setTimeout(()=>{O.value=!0},r),t(()=>{clearTimeout(n)});return}}O.value=s.value}),{mergedClsPrefix:t,active:O,mergedStrokeWidth:i(()=>{let{strokeWidth:t}=e;if(t!==void 0)return t;let{size:n}=e;return cr[typeof n==`number`?`medium`:n]}),cssVars:n?void 0:a,themeClass:o?.themeClass,onRender:o?.onRender}},render(){let{$slots:e,mergedClsPrefix:t,description:n}=this,r=e.icon&&this.rotate,i=(n||e.description)&&(T(),F(`div`,{class:_(`${t}-spin-description`)},[B(()=>n||e.description?.())],2)),a=e.icon?(T(),F(`div`,{key:1,class:_([`${t}-spin-body`,this.themeClass])},[o(`div`,{class:_([`${t}-spin`,r&&`${t}-spin--rotate`]),style:j(e.default?``:this.cssVars)},[B(()=>e.icon())],6),B(()=>i)],2)):(T(),F(`div`,{key:2,class:_([`${t}-spin-body`,this.themeClass])},[(T(),l(de,{clsPrefix:t,style:j(e.default?``:this.cssVars),stroke:this.stroke,"stroke-width":this.mergedStrokeWidth,radius:this.radius,scale:this.scale,class:_(`${t}-spin`)},null,8,[`clsPrefix`,`style`,`stroke`,`stroke-width`,`radius`,`scale`,`class`])),B(()=>i)],2));return this.onRender?.(),e.default?(T(),F(`div`,{key:3,class:_([`${t}-spin-container`,this.themeClass]),style:j(this.cssVars)},[o(`div`,{class:_([`${t}-spin-content`,this.active&&`${t}-spin-content--spinning`,this.contentClass]),style:j(this.contentStyle)},[B(()=>e.default?.())],6),U(w,{name:`fade-in-transition`},{default:()=>this.active?a:null},1024)],6)):a}}),dr={class:`ad-page`},ei={class:`ad-page-head`},ti={class:`ad-head-actions`},ni=[`disabled`],ri={class:`ad-toolbar`},ii=[`title`],ai={class:`ad-result-meta`},oi={class:`ad-panel ad-table-panel`},si={class:`ad-res-head`},ci={class:`ad-res-head-meta`},li={class:`ad-res-head-actions`},ui=[`href`],di={key:0,class:`ad-drawer-loading`},ea={key:1,class:`ad-error-block compact`},ta={class:`ad-res-summary`},na={class:`ad-res-summary-item`},ra={class:`num`},ia={class:`ad-res-summary-item`},aa={class:`num`},oa={class:`ad-res-summary-item`},sa={class:`num`},ca={class:`ad-res-summary-item`},la={class:`num`},ua={key:0,class:`ad-res-versions`},da={class:`ad-res-version-head`},eo={class:`ad-res-version-name`},to={class:`ad-dim`},no={class:`ad-res-card-head`},ro={class:`mono ad-res-label`},io={key:0,class:`ad-tag plain`},ao={key:1,class:`ad-tag plain`},oo={key:2,class:`ad-tag warn`},so={key:0,class:`ad-res-anomaly`},co={class:`ad-res-files`},lo={key:0,class:`ad-seg`},uo={class:`ad-res-file-name`},es=[`title`],ts={key:0,class:`ad-dim ad-res-nofile`},ns={key:1,class:`ad-empty-note`},f=50,rs={__name:`AdminResources`,setup(e){let t=re(),n=b(String(t.query.q||``)),r=b(`DateCreated`),O=b(`Descending`),l=b(1),Y=b(0),y=b([]),N=b(!1),te=[{label:`按入库时间`,value:`DateCreated`},{label:`按标题`,value:`SortName`},{label:`按年份`,value:`ProductionYear`},{label:`按评分`,value:`CommunityRating`},{label:`按时长`,value:`Runtime`}],G=0,k=null,w=0,j=i(()=>({page:l.value,pageSize:f,itemCount:Y.value,showSizePicker:!1,pageSlot:7})),ie=i(()=>Math.max(1,Math.ceil(Y.value/f)));async function P(){let e=++G;N.value=!0;try{let t=h({Recursive:`true`,IncludeItemTypes:`Movie`,StartIndex:(l.value-1)*f,Limit:f,SortBy:r.value,SortOrder:O.value,SearchTerm:n.value.trim()}),i=await ne(`/Users/${d.value}/Items?${t}`);if(e!==G)return;y.value=i&&i.Items||[],Y.value=i&&i.TotalRecordCount||0}catch(t){if(e!==G)return;t&&!t.handled&&et(t),y.value=[],Y.value=0}finally{e===G&&(N.value=!1)}}C(n,()=>{clearTimeout(k),l.value=1,k=setTimeout(P,300)}),C(()=>t.query.q,e=>{let t=String(e||``);t!==n.value&&(n.value=t)});function oe(e){e!==l.value&&(l.value=e,P())}function le(e){r.value=e,l.value=1,P()}function ue(){O.value=O.value===`Ascending`?`Descending`:`Ascending`,l.value=1,P()}let J=b(!1),L=b(null),R=b(!1),S=b(``),W=b(null),V=i(()=>L.value&&L.value.Name||`资源详情`),Z=i(()=>W.value&&W.value.versions||[]),_=i(()=>Z.value.reduce((e,t)=>e+(t.resources&&t.resources.length||0),0)),de=i(()=>Z.value.reduce((e,t)=>e+(t.resources||[]).reduce((e,t)=>e+(t.files&&t.files.length||0),0),0)),B=i(()=>{let e=L.value;if(!e)return[];let t=[];return e.ProductionYear&&t.push(String(e.ProductionYear)),e.PremiereDate&&t.push(String(e.PremiereDate).slice(0,10)),e.RunTimeTicks&&t.push(E(e.RunTimeTicks)),e.CommunityRating&&t.push(`★ ${Number(e.CommunityRating).toFixed(1)}`),W.value&&W.value.code&&t.push(W.value.code),t});async function g(e){let t=++w;L.value=e,J.value=!0,R.value=!0,S.value=``,W.value=null;try{let n=await ne(`/EmbyNext/Items/${encodeURIComponent(e.Id)}/Resources`);if(t!==w)return;W.value=n}catch(e){if(t!==w)return;e&&!e.handled&&et(e),S.value=e&&e.message||`加载失败`}finally{t===w&&(R.value=!1)}}let tt=i(()=>[{title:`海报`,key:`poster`,width:64,render:e=>a(`div`,{class:`ad-thumb-wrap`},[e.ImageTags&&e.ImageTags.Primary?a(`img`,{class:`ad-thumb`,src:ee(e.Id,`Primary`,96),loading:`lazy`,alt:``}):a(`span`,{class:`ad-thumb-ph`},[a(A,{name:`film`,size:`sm`})])])},{title:`影片`,key:`name`,minWidth:280,render:e=>a(`div`,{class:`ad-cell-title`},[a(`div`,{class:`ad-cell-title-main`},[a(`span`,{class:`ad-cell-strong`},e.Name||`影片 #${e.Id}`),e.ImageTags&&e.ImageTags.Primary?null:a(`span`,{class:`ad-tag warn tiny`},`缺海报`)]),a(`div`,{class:`ad-cell-sub`},[a(`span`,{class:`mono`},`#${e.Id}`),e.OriginalTitle?a(`span`,null,e.OriginalTitle):null])])},{title:`年份`,key:`ProductionYear`,width:76,render:e=>a(`span`,{class:`mono`},e.ProductionYear||`—`)},{title:`评分`,key:`CommunityRating`,width:82,render:e=>a(`span`,{class:`mono`},e.CommunityRating?Number(e.CommunityRating).toFixed(1):`—`)},{title:`时长`,key:`RunTimeTicks`,width:104,render:e=>a(`span`,{class:`mono`},E(e.RunTimeTicks)||`—`)},{title:`入库时间`,key:`DateCreated`,width:154,render:e=>a(`span`,{class:`mono ad-dim`},c(e.DateCreated)||`—`)},{title:`操作`,key:`actions`,width:142,render:e=>a(`div`,{class:`ad-row-actions`},[a(`button`,{class:`ad-btn tiny primary`,type:`button`,onClick:function(e){return t=>{t.stopPropagation(),e()}}(()=>g(e))},`资源`),a(`a`,{class:`ad-btn tiny`,href:`#/item/${e.Id}`,target:`_blank`,rel:`noopener`,onClick:e=>e.stopPropagation()},`详情`)])}]),nt=e=>({style:`cursor: pointer;`,onClick:()=>g(e)});return D(P),$(()=>{clearTimeout(k),G++,w++}),(e,t)=>(T(),F(`div`,dr,[o(`header`,ei,[t[4]||(t[4]=o(`div`,null,[o(`h1`,null,`媒体资源`),o(`p`,null,`影片维度的资源浏览：点击任意行打开版本 / 资源 / 文件清单`)],-1)),o(`div`,ti,[o(`button`,{class:`ad-btn`,type:`button`,disabled:N.value,onClick:P},[U(A,{name:`activity`,size:`sm`}),t[3]||(t[3]=H(` 刷新 `,-1))],8,ni)])]),o(`div`,ri,[U(M(se),{value:n.value,"onUpdate:value":t[0]||(t[0]=e=>n.value=e),clearable:``,size:`small`,placeholder:`搜索标题 / 番号 / 演员`,class:`ad-search-input`,"aria-label":`搜索媒体资源`},{prefix:v(()=>[U(A,{name:`search`,size:`sm`})]),_:1},8,[`value`]),U(M(ae),{value:r.value,options:te,size:`small`,class:`ad-sort-select`,"aria-label":`排序字段`,"onUpdate:value":le},null,8,[`value`]),o(`button`,{class:`ad-btn`,type:`button`,title:O.value===`Ascending`?`当前升序，点击切换为降序`:`当前降序，点击切换为升序`,onClick:ue},[U(A,{name:`sort`,size:`sm`,class:x(O.value===`Descending`?`flip`:``)},null,8,[`class`]),H(` `+u(O.value===`Ascending`?`升序`:`降序`),1)],8,ii),t[7]||(t[7]=o(`span`,{class:`ad-toolbar-spacer`},null,-1)),o(`span`,ai,[N.value&&!y.value.length?(T(),F(s,{key:0},[t[5]||(t[5]=o(`span`,{class:`spinner`},null,-1)),t[6]||(t[6]=H(` 加载中…`,-1))],64)):(T(),F(s,{key:1},[H(`共 `+u(Y.value.toLocaleString(`zh-CN`))+` 部 · 第 `+u(l.value)+` / `+u(ie.value)+` 页`,1)],64))])]),o(`div`,oi,[U(M(ce),{columns:tt.value,data:y.value,loading:N.value,pagination:j.value,"row-key":e=>e.Id,"row-props":nt,remote:``,bordered:!1,"single-line":!0,"scroll-x":920,size:`small`,"onUpdate:page":oe},null,8,[`columns`,`data`,`loading`,`pagination`,`row-key`])]),U(M(ar),{show:J.value,width:560,placement:`right`,"onUpdate:show":t[2]||(t[2]=e=>{e||(J.value=!1,w++,R.value=!1)})},{default:v(()=>[U(M(or),{title:V.value,closable:``,"native-scrollbar":!1},{default:v(()=>[L.value?(T(),F(s,{key:0},[o(`div`,si,[o(`div`,ci,[(T(!0),F(s,null,m(B.value,(e,t)=>(T(),F(`span`,{key:t,class:`ad-tag plain`},u(e),1))),128))]),o(`div`,li,[o(`a`,{class:`ad-btn tiny`,href:`#/item/${L.value.Id}`,target:`_blank`,rel:`noopener`},[U(A,{name:`external`,size:`sm`}),t[8]||(t[8]=H(` 媒体中心详情 `,-1))],8,ui)])]),R.value?(T(),F(`div`,di,[U(M(ur),{size:`small`}),t[9]||(t[9]=o(`span`,null,`正在加载资源清单…`,-1))])):S.value?(T(),F(`div`,ea,[U(A,{name:`alert`,size:`lg`}),o(`div`,null,[t[10]||(t[10]=o(`strong`,null,`资源加载失败`,-1)),o(`p`,null,u(S.value),1)]),o(`button`,{class:`ad-btn`,type:`button`,onClick:t[1]||(t[1]=e=>g(L.value))},`重试`)])):W.value?(T(),F(s,{key:2},[o(`div`,ta,[o(`div`,na,[o(`span`,ra,u(Z.value.length),1),t[11]||(t[11]=o(`span`,{class:`lbl`},`版本`,-1))]),o(`div`,ia,[o(`span`,aa,u(_.value),1),t[12]||(t[12]=o(`span`,{class:`lbl`},`资源`,-1))]),o(`div`,oa,[o(`span`,sa,u(de.value),1),t[13]||(t[13]=o(`span`,{class:`lbl`},`文件`,-1))]),o(`div`,ca,[o(`span`,la,u(W.value.images&&W.value.images.backdrops||0),1),t[14]||(t[14]=o(`span`,{class:`lbl`},`剧照`,-1))])]),Z.value.length?(T(),F(`div`,ua,[(T(!0),F(s,null,m(Z.value,e=>(T(),F(`section`,{key:e.id,class:`ad-res-version`},[o(`header`,da,[o(`span`,eo,u(e.name||`默认版本`),1),o(`span`,to,u((e.resources||[]).length)+` 份资源`,1)]),(T(!0),F(s,null,m(e.resources,e=>(T(),F(`article`,{key:e.id,class:`ad-res-card`},[o(`div`,no,[o(`span`,ro,u(e.label||`默认`),1),e.segmented?(T(),F(`span`,io,`CD 分段 `+u((e.files||[]).length)+` 段`,1)):(T(),F(`span`,ao,`完整资源`)),e.status&&e.status!==`ok`?(T(),F(`span`,oo,`待核对 · `+u(e.status),1)):z(``,!0)]),e.anomalyReason?(T(),F(`div`,so,[U(A,{name:`alert`,size:`sm`}),H(` `+u(e.anomalyReason),1)])):z(``,!0),o(`div`,co,[(T(!0),F(s,null,m(e.files,e=>(T(),F(`div`,{key:e.id,class:`ad-res-file`},[e.segment?(T(),F(`span`,lo,`CD`+u(e.segment),1)):z(``,!0),o(`span`,uo,u(e.fileName),1),o(`span`,{class:`ad-res-file-path mono`,title:e.relativePath},u(e.relativePath),9,es)]))),128)),(e.files||[]).length?z(``,!0):(T(),F(`div`,ts,`没有文件记录`))])]))),128))]))),128))])):(T(),F(`div`,ns,`该影片暂无版本与资源记录`))],64)):z(``,!0)],64)):z(``,!0)]),_:1},8,[`title`])]),_:1},8,[`show`])]))}};export{rs as default};