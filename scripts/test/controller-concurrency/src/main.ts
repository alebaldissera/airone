import axios from "axios";

void (async () => {
    const responses = await Promise.all([
        axios.post("http://127.0.0.1:8000/functions/hello-world/invoke", {}),
        axios.post("http://127.0.0.1:8000/functions/hello-world/invoke", {}),
        axios.post("http://127.0.0.1:8000/functions/hello-world/invoke", {}),
        axios.post("http://127.0.0.1:8000/functions/hello-world/invoke", {}),
        axios.post("http://127.0.0.1:8000/functions/hello-world/invoke", {}),
        axios.post("http://127.0.0.1:8000/functions/hello-world/invoke", {}),
        axios.post("http://127.0.0.1:8000/functions/hello-world/invoke", {}),
    ]);

    console.log(responses)
})()
