-- Local visual packets. Optional native attention request on compatible clients. No game audio or CVar changes.
local N=NyaScream
local frame=CreateFrame("Frame",nil,UIParent)
frame:SetFrameStrata("TOOLTIP"); frame:SetPoint("TOPLEFT",UIParent,"TOPLEFT",10,-10)
frame:SetWidth(280); frame:SetHeight(22)
local cells,colors={},{{1,0,0},{0,1,0},{0,0,1},{1,1,0},{1,0,1},{0,1,1}}
for i=1,20 do
 local t=frame:CreateTexture(nil,"OVERLAY"); t:SetWidth(14); t:SetHeight(22)
 t:SetPoint("TOPLEFT",frame,"TOPLEFT",(i-1)*14,0); cells[i]=t
end
local function paint(i,k) local c=colors[k+1]; cells[i]:SetTexture(c[1],c[2],c[3],1) end
local function digits(t,n,k) for i=k-1,0,-1 do t[#t+1]=math.floor(n/4^i)%4 end end
local seq=math.floor(GetTime()*1000)%256
local queue,untilTime={},nil
local eventID={}; for i,e in ipairs(N.events) do eventID[e[1]]=i end
local function render(p)
 seq=(seq+1)%256; local d={}; digits(d,seq,4); digits(d,p.event,2); digits(d,p.volume,4); digits(d,p.sound,1); digits(d,p.flags,2)
 local sum=0; for i,v in ipairs(d) do sum=sum+i*v end; digits(d,sum%64,3)
 for i=1,4 do paint(i,(i%2==1) and 4 or 5) end
 for i,v in ipairs(d) do paint(i+4,v) end
 untilTime=GetTime()+1.8; frame:Show()
 -- Restore the client-side attention request used in 0.4.0, only for
 -- packets with the flash flag. The Windows worker still handles the
 -- actual repeated flash and all audio; it does not listen for shell flashes.
 if math.floor(p.flags/2)%2==1 and type(_G.FlashWindow)=="function" then
  if not N.Focus or N.Focus()~=true then pcall(_G.FlashWindow) end
 end
end
function N.ClearPackets() queue={}; untilTime=nil; frame:Hide() end
function N.SendPacket(kind,preview)
 local db=N.db; local p=db and db.profiles[kind]; if not p or not eventID[kind] then return end
 local audio=p.audio and p.sound~=3 and p.volume>0
 local flags=(audio and 1 or 0)+(not preview and p.flash and 2 or 0)+( (preview or not db.backgroundOnly) and 4 or 0)
 if flags%4==0 then return end
 local q={event=preview and 14 or eventID[kind],volume=p.volume,sound=p.sound,flags=flags}
 if not untilTime then render(q) elseif #queue<32 then queue[#queue+1]=q else N.Say("Очередь уведомлений заполнена.") end
end
frame:SetScript("OnUpdate",function()
 if untilTime and GetTime()>=untilTime then
  if #queue>0 then render(table.remove(queue,1)) else untilTime=nil; frame:Hide() end
 end
end)
frame:Hide()
