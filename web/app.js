const form = document.querySelector("#passwordForm");
const formError = document.querySelector("#formError");
const lengthInput = document.querySelector("#length");
const postButton = document.querySelector("#postButton");
const passwordOutput = document.querySelector("#passwordOutput");
const lastMethod = document.querySelector("#lastMethod");
const lastLength = document.querySelector("#lastLength");
const serverStatus = document.querySelector("#serverStatus");
const healthButton = document.querySelector("#healthButton");
const optionsButton = document.querySelector("#optionsButton");
const healthOutput = document.querySelector("#healthOutput");
const optionsOutput = document.querySelector("#optionsOutput");

const minLength = 1;
const maxLength = 128;

function collectFormData() {
  const data = new FormData(form);

  return {
    length: Number(lengthInput.value),
    lowercase: data.has("lowercase"),
    uppercase: data.has("uppercase"),
    digits: data.has("digits"),
    specials: data.has("specials")
  };
}

function validateForm() {
  const request = collectFormData();

  if (!Number.isInteger(request.length)) {
    return "Довжина має бути цілим числом.";
  }

  if (request.length < minLength || request.length > maxLength) {
    return `Довжина має бути від ${minLength} до ${maxLength}.`;
  }

  if (!request.lowercase && !request.uppercase && !request.digits && !request.specials) {
    return "Оберіть хоча б один набір символів.";
  }

  return "";
}

function setFormError(message) {
  formError.textContent = message;
}

function prettyJSON(data) {
  return JSON.stringify(data, null, 2);
}

async function readJSONResponse(response) {
  const data = await response.json();

  if (!response.ok) {
    throw new Error(data.error || "Сервер повернув помилку.");
  }

  return data;
}

async function requestPassword(method) {
  const validationMessage = validateForm();
  if (validationMessage) {
    setFormError(validationMessage);
    return;
  }

  setFormError("");
  const request = collectFormData();

  const response = method === "GET"
    ? await fetch(`/api/password?${new URLSearchParams({
      length: String(request.length),
      lowercase: String(request.lowercase),
      uppercase: String(request.uppercase),
      digits: String(request.digits),
      specials: String(request.specials)
    })}`)
    : await fetch("/api/password", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(request)
    });

  const data = await readJSONResponse(response);
  passwordOutput.textContent = data.password;
  lastMethod.textContent = method;
  lastLength.textContent = data.length;
}

async function loadHealth() {
  const response = await fetch("/api/health");
  const data = await readJSONResponse(response);
  serverStatus.textContent = `${data.status}: ${data.service}`;
  healthOutput.textContent = prettyJSON(data);
}

async function loadOptions() {
  const response = await fetch("/api/options");
  const data = await readJSONResponse(response);
  optionsOutput.textContent = prettyJSON(data);
}

function showRequestError(error) {
  setFormError(error.message);
}

form.addEventListener("submit", (event) => {
  event.preventDefault();
  requestPassword("GET").catch(showRequestError);
});

postButton.addEventListener("click", () => {
  requestPassword("POST").catch(showRequestError);
});

healthButton.addEventListener("click", () => {
  loadHealth().catch((error) => {
    serverStatus.textContent = "Помилка";
    healthOutput.textContent = prettyJSON({ error: error.message });
  });
});

optionsButton.addEventListener("click", () => {
  loadOptions().catch((error) => {
    optionsOutput.textContent = prettyJSON({ error: error.message });
  });
});

loadHealth().catch(() => {
  serverStatus.textContent = "Не відповідає";
});
