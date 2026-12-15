const API = "/api/tasks";

const list = document.getElementById("task-list");
const form = document.getElementById("task-form");
const input = document.getElementById("task-input");
const statusLabel = document.getElementById("status");
const errorLabel = document.getElementById("error");

async function request(url, options = {}) {
    const response = await fetch(url, options);

    if (!response.ok) {
        throw new Error(`HTTP ${response.status}`);
    }

    return response;
}

async function loadTasks() {
    try {
        const response = await request(API);
        const tasks = await response.json();

        statusLabel.textContent = "● API Online";
        statusLabel.className = "online";
        errorLabel.textContent = "";

        list.replaceChildren();

        const completed = tasks.filter(task => task.completed).length;

        document.getElementById("total").textContent = tasks.length;
        document.getElementById("pending").textContent =
            tasks.length - completed;
        document.getElementById("completed").textContent = completed;

        for (const task of tasks) {
            const item = document.createElement("li");

            const checkbox = document.createElement("input");
            checkbox.type = "checkbox";
            checkbox.checked = task.completed;
            checkbox.setAttribute("aria-label", task.title);

            checkbox.addEventListener("change", async () => {
                try {
                    await request(`${API}/${task.id}`, {
                        method: "PATCH",
                        headers: {
                            "Content-Type": "application/json"
                        },
                        body: JSON.stringify({
                            completed: checkbox.checked
                        })
                    });

                    await loadTasks();
                } catch {
                    checkbox.checked = task.completed;
                    errorLabel.textContent = "Could not update task.";
                }
            });

            const title = document.createElement("span");
            title.textContent = task.title;

            if (task.completed) {
                title.classList.add("done");
            }

            const deleteButton = document.createElement("button");
            deleteButton.textContent = "Delete";
            deleteButton.className = "delete";

            deleteButton.addEventListener("click", async () => {
                try {
                    await request(`${API}/${task.id}`, {
                        method: "DELETE"
                    });

                    await loadTasks();
                } catch {
                    errorLabel.textContent = "Could not delete task.";
                }
            });

            item.append(checkbox, title, deleteButton);
            list.appendChild(item);
        }

    } catch {
        statusLabel.textContent = "● API Offline";
        statusLabel.className = "offline";
        errorLabel.textContent = "Could not load tasks.";
    }
}

form.addEventListener("submit", async event => {
    event.preventDefault();

    const title = input.value.trim();

    if (!title) return;

    try {
        await request(API, {
            method: "POST",
            headers: {
                "Content-Type": "application/json"
            },
            body: JSON.stringify({ title })
        });

        input.value = "";
        await loadTasks();

    } catch {
        errorLabel.textContent = "Could not create task.";
    }
});

loadTasks();