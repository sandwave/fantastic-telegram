29 Jun 26 
Start time 8:30PM 
End time 11:49PM ~ 3hours 30mins
 
1. Non obvious would be /orders calling /menu/item/ to retrieve if the menu item was available. Reason would be to create proper boundaries, scope and ownership between different APIs especially if there are enhancements going forward. Coupling to the DB might present other problems when scaling. DB structure / design often as important as API design - I've arranged categories as parent to enable seasonal / start - end for items categorically for ease of management.


2. In production, this wouldn't happen as team work, approvals and proper deployment process are required - if I did I would probably lose my job and a total failure in following deployment processes. However, to technically answer the question, I will leverage on API naming and API Gateway routing tables here. There will be a v2/menu and a /menu, I'll have to get the necessary approvals and work with application team for a consensus and communicate accordingly that the endpoint will have to updated for this call. The API can go live prior to the application update. This requires teamwork.

3. To be honest, I started with DB design then onto understanding API, RabbitMQ. Felt I bit though more I could chew using transactions. If I had another 2 hours, I would spend polishing and improving on code quality, and getting RabbitMQ / logging proper, or creating a logger for menu. 


4. User onboarding, Payment processing / management, kitchen / store processes, push notifications, payment history, customer loyalty, user location + store location management from the top of my head. All these are very important and missing. We do have a nice menu / order scaffold though.