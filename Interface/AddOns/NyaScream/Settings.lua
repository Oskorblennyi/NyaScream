local N=NyaScream
local controls={}; local selected=2
local function text(parent,value,x,y,width,style)
 local t=parent:CreateFontString(nil,"ARTWORK",style or "GameFontHighlightSmall")
 t:SetPoint("TOPLEFT",x,y); t:SetWidth(width or 430); t:SetJustifyH("LEFT"); t:SetText(value); return t
end
local function panel(name,parent,frameName)
 local p=CreateFrame("Frame",frameName,InterfaceOptionsFramePanelContainer or UIParent); p.name=name; p.parent=parent; p:Hide()
 InterfaceOptions_AddCategory(p); p:SetScript("OnShow",function() N.Refresh() end); p.refresh=function() N.Refresh() end; return p
end
local function check(p,key,label,x,y,get,set)
 local c=CreateFrame("CheckButton","NyaScreamCheck"..key,p,"UICheckButtonTemplate"); c:SetWidth(24); c:SetHeight(24); c:SetPoint("TOPLEFT",x,y)
 local t=c:CreateFontString(nil,"OVERLAY","GameFontHighlight"); t:SetPoint("LEFT",c,"RIGHT",3,0); t:SetText(label)
 c:SetScript("OnClick",function(self) set(not not self:GetChecked()); N.Refresh() end)
 controls[key]={refresh=function() c:SetChecked(get() and 1 or 0) end}; return c
end
local function button(p,label,x,y,w,fn)
 local b=CreateFrame("Button",nil,p,"UIPanelButtonTemplate"); b:SetWidth(w); b:SetHeight(22); b:SetPoint("TOPLEFT",x,y); b:SetText(label); b:SetScript("OnClick",fn); return b
end
local function slider(p,key,label,x,y,min,max,step,get,set,unit)
 local title=text(p,"",x,y,300,"GameFontNormal"); local s=CreateFrame("Slider","NyaScreamSlider"..key,p,"OptionsSliderTemplate")
 s:SetPoint("TOPLEFT",x,y-22); s:SetWidth(240); s:SetHeight(16); s:SetMinMaxValues(min,max); s:SetValueStep(step)
 local low=_G[s:GetName().."Low"]; local high=_G[s:GetName().."High"]; local st=_G[s:GetName().."Text"]
 if low then low:SetText(min..unit) end; if high then high:SetText(max..unit) end; if st then st:SetText("") end
 local refreshing=false; local function display(v) title:SetText(label..": "..v..unit) end
 s:SetScript("OnValueChanged",function(_,v) if not refreshing then local n=math.floor(v/step+.5)*step; set(n); display(n) end end)
 controls[key]={refresh=function() refreshing=true; local v=get(); s:SetValue(v); display(v); refreshing=false end}
end
local function dropdown(p,key,x,y,width,items,get,set)
 local d=CreateFrame("Frame","NyaScreamDrop"..key,p,"UIDropDownMenuTemplate"); d:SetPoint("TOPLEFT",x,y)
 UIDropDownMenu_SetWidth(d,width)
 UIDropDownMenu_Initialize(d,function()
  for i,item in ipairs(items) do local id=i; local info=UIDropDownMenu_CreateInfo(); info.text=item; info.value=id; info.checked=get()==id
   info.func=function() set(id); N.Refresh() end; UIDropDownMenu_AddButton(info) end
 end)
 controls[key]={refresh=function() UIDropDownMenu_SetSelectedValue(d,get()); UIDropDownMenu_SetText(d,items[get()]) end}
end
function N.Refresh() if not N.db then return end; for _,c in pairs(controls) do c.refresh() end end
function N.MakeSettings()
 if N.panel or type(InterfaceOptions_AddCategory)~="function" then return end
 local db=N.db; local p=panel("NyaScream",nil,"NyaScreamOptionsPanel"); N.panel=p
 local function key() return N.events[selected][1] end
 local function profile() return db.profiles[key()] end
 local names={}; for i,e in ipairs(N.events) do names[i]=e[2] end
 text(p,"NyaScream 0.4.1",16,-16,430,"GameFontNormalLarge")
 check(p,"enabled","Уведомления включены",16,-42,function() return db.enabled end,function(v) db.enabled=v; if not v then N.ClearPackets() end end)
 check(p,"backgroundOnly","Только при неактивном окне WoW",16,-66,function() return db.backgroundOnly end,function(v) db.backgroundOnly=v end)
 text(p,"Тип уведомления",16,-97,430,"GameFontNormal")
 dropdown(p,"event",0,-113,330,names,function() return selected end,function(v) selected=v end)
 local enabled=check(p,"eventEnabled","Уведомление включено",16,-149,function() return db.events[key()] end,function(v) if key()~="disconnect" then db.events[key()]=v end end)
 local old=controls.eventEnabled.refresh; controls.eventEnabled.refresh=function() old(); if key()=="disconnect" then enabled:Disable() else enabled:Enable() end end
 check(p,"eventFlash","Оранжевое мигание",16,-174,function() return profile().flash end,function(v) profile().flash=v end)
 check(p,"eventAudio","Воспроизводить звук",16,-199,function() return profile().audio end,function(v) profile().audio=v end)
 text(p,"Звук уведомления",16,-232,430,"GameFontNormal")
 dropdown(p,"sound",0,-248,330,{"Nya! — фирменный звук","Стандартный сигнал","Свой звук (Custom.wav)","Без звука"},function() return profile().sound+1 end,function(v) profile().sound=v-1 end)
 slider(p,"volume","Громкость",20,-287,0,100,1,function() return profile().volume end,function(v) profile().volume=v end,"%")
 button(p,"Звук",16,-340,100,function() N.SendPacket(key(),true) end)
 button(p,"Тест через 5 с",125,-340,135,function() N.TestDelayed(key()) end)
 button(p,"Звук всем",270,-340,110,function() local s=profile().sound; for _,v in pairs(db.profiles) do v.sound=s end; N.Refresh() end)
 button(p,"Сброс события",16,-370,130,function() local d=N.Defaults(); db.profiles[key()]=d.profiles[key()]; db.events[key()]=d.events[key()]; N.Refresh() end)
 local status=text(p,"",16,-410,430); controls.status={refresh=function() status:SetText(key()=="disconnect" and "Отключение от сервера пока не поддерживается." or N.Status()) end}
 p.default=function() N.Reset() end
 local advanced=panel("Дополнительно","NyaScream","NyaScreamAdvancedPanel")
 text(advanced,"Дополнительные настройки",16,-16,430,"GameFontNormalLarge")
 slider(advanced,"lead","DBM: предупредить за",20,-55,1,60,1,function() return db.lead end,function(v) db.lead=v end," с")
 text(advanced,"Для независимого звука и мигания запустите NyaScream.exe. Настройки звука WoW не меняются. Маркер в левом верхнем углу появляется кратковременно при событии.",16,-130,430)
 text(advanced,"Свой звук: Windows\\Sounds\\Custom.wav (PCM 16-bit, моно/стерео). Настроенная громкость применяется и к этому файлу. Отключение от сервера пока недоступно.",16,-205,430)
 button(advanced,"Сбросить всё",16,-300,130,function() N.Reset() end)
 advanced.default=function() N.Reset() end
 -- This edition uses the packet bridge exclusively; retain legacy data for rollback.
 db.bridge=true
 N.Refresh()
end
