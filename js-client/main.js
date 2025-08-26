const { io } = require('socket.io-client');

function main() {
    const client = io('http://127.0.0.1:3000');

    client.on('connect', () => {
        console.log('Connected to server!');

        testPingPong(client);
        testMessages(client);
        testRequestResponse(client);
        testBroadcast(client);
    });

    client.on('connect_error', (error) => {
        console.log('Connection error:', error);
    });

    client.on('disconnect', (reason) => {
        console.log('Disconnected:', reason);
    });

    client.on('pong', (data) => {
        console.log('Received pong:', data);
    });

    client.on('message_response', (data) => {
        console.log('Received message response:', data);
    });

    client.on('response', (data) => {
        console.log('Received response:', data);
    });

    client.on('broadcast_message', (data) => {
        console.log('Received broadcast:', data);
    });
}

function testPingPong(client) {
    setInterval(() => {
        console.log('Sending ping...');
        client.emit('ping', 'Client ping message');
    }, 5000);
}

function testMessages(client) {
    let messageCount = 0;
    setInterval(() => {
        messageCount++;
        const message = `Test message #${messageCount} from client`;
        console.log(`Sending message: ${message}`);
        client.emit('message', message);
    }, 7000);
}

function testRequestResponse(client) {
    let requestCount = 0;
    setInterval(() => {
        requestCount++;
        const requestId = `req-${requestCount}-${Math.floor(Date.now() / 1000)}`;
        console.log(`Sending request: ${requestId}`);
        client.emit('request', requestId);
    }, 10000);
}

function testBroadcast(client) {
    let broadcastCount = 0;
    setInterval(() => {
        broadcastCount++;
        const message = `Broadcast message #${broadcastCount}`;
        console.log(`Sending broadcast: ${message}`);
        client.emit('broadcast', message);
    }, 15000);
}

main();