function waitFor(msTime) {
    return new Promise((res, _) => {
        setTimeout(() => {
            res();
        }, msTime);
    });
}

exports.main = async function() {
    await waitFor(35 * 1000); // 35s
    return "This function should have been timed out";
}
