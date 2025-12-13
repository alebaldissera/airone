import axios from "axios";

const data = {
    function: 'hello-world',
    image: '192.168.122.3:80/examples/hello-world:latest',
    timeout: 30,
    payload: 'this is a test payload'
}

void (async () => {
    const responses = await Promise.all([
        axios.post("http://127.0.0.1:8080/functions/invoke", data),
        axios.post("http://127.0.0.1:8080/functions/invoke", data),
    ]);

    console.log(responses)
})()
