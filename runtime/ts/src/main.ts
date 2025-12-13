import axios, { type AxiosResponse } from 'axios';
import { ErrorEvent, EventSource } from 'eventsource';

/**
 * Here we are missing the read of the function code and execute it, then return the value
 */

interface Event {
    id: string,
    payload: string,
}

interface Response {
    response: string
}

if (!process.env.HOST) {
    throw new Error("Environment variable HOST is not defined");
}

if (!process.env.FUNCTION_NAME) {
    throw new Error("Environment variable FUNCTION_NAME is not defined");
}

if (!process.env.INSTANCE_ID) {
    throw new Error("Environment variable INSTANCE_ID is not defined");
}

const endpoint = `http://${process.env.HOST}:${process.env.PORT ?? "8080"}`;
const es: EventSource = new EventSource(`${endpoint}/functions/${process.env.FUNCTION_NAME}/${process.env.INSTANCE_ID}/events`);

es.addEventListener('open', ()=> {
    console.log('Connected to server');
})

es.addEventListener('error', (ev: ErrorEvent) => {
    console.log(ev);
});

es.addEventListener('message', async (event: MessageEvent) => {
    console.log(event);
    console.log(event.data)

    const parsedEvent: Event = JSON.parse(event.data);
    console.log(parsedEvent.payload)

    const src: (...args: unknown[]) => unknown | Promise<unknown> = require('./function/main')["main"];

    const fnResponse: unknown = await Promise.resolve(src(parsedEvent.payload));
    console.log(fnResponse);

    const response: AxiosResponse =
        await axios.post(
            `${endpoint}/invocations/${parsedEvent.id}/result`,
            {
                response: JSON.stringify(fnResponse),
            } satisfies Response);

    if (response.status !== 200) {
        console.log(response.statusText);
        console.log(response.data);
    }
});
