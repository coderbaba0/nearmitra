const {test}=require('node:test'),assert=require('node:assert/strict'),chat=require('./chat-routing.js');
test('A different stable peer at the same IP does not inherit routing or history',()=>{
 const peers=[{id:'new-phone',internet_device_id:'new-stable',ip:'192.0.2.8',is_online:true}];
 const old={id:'old-phone',internet_device_id:'old-stable',ip:'192.0.2.8'};
 assert.equal(chat.resolve(old,peers,{},{}).mode,'offline');
 assert.equal(chat.matches({peer_id:'old-phone',peer_ip:'192.0.2.8'},peers[0],peers,{}),false);
 assert.equal(chat.matches({peer_id:'192.0.2.8',peer_ip:'192.0.2.8'},peers[0],peers,{}),false);
 assert.equal(chat.matches({peer_id:'192.0.2.8',peer_ip:'192.0.2.8'},{id:'192.0.2.8',ip:'192.0.2.8'},[],{}),false);
 assert.equal(chat.matches({peer_id:'192.0.2.8'},peers[0],peers,{'192.0.2.8':'new-stable'}),false);
 assert.equal(chat.matches({peer_id:'new-stable',peer_ip:'192.0.2.8'},peers[0],peers,{}),true);
});
test('Presence labels separate discovery, completed hello and disconnect',()=>{
 assert.match(chat.presenceLabel({is_online:true,nearby_state:'discovered'}),/^Discovered/);
 assert.match(chat.presenceLabel({is_online:true,nearby_state:'reachable'}),/^Reachable/);
 assert.equal(chat.presenceLabel({is_online:false}),'Disconnected');
});
