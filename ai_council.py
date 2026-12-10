from openai import OpenAI

ollama = OpenAI(
    base_url="http://127.0.0.1:11434/v1",
    api_key="ollama"
)

def ask(model, prompt):
    response = ollama.chat.completions.create(
        model=model,
        messages=[{"role": "user", "content": prompt}],
        temperature=0.3
    )
    return response.choices[0].message.content

def council(task):
    print("\n[QWEN] Разрабатывает решение...\n")
    solution = ask(
        "qwen2.5:0.5b",
        "Ты Python/Go разработчик. Реши задачу:\n" + task
    )
    print(solution)

    print("\n[TINYLLAMA] Проверяет решение...\n")
    review = ask(
        "tinyllama:1.1b",
        "Ты строгий аудитор кода. Найди ошибки и предложи "
        "улучшения. Не выдумывай проблемы.\n\nРешение:\n" + solution
    )
    print(review)

    print("\n[QWEN] Учитывает замечания...\n")
    final = ask(
        "qwen2.5:0.5b",
        "Исправь решение с учетом замечаний аудитора.\n\n"
        "Задача:\n" + task +
        "\n\nИсходное решение:\n" + solution +
        "\n\nАудит:\n" + review
    )
    print(final)

if __name__ == "__main__":
    print("=== AI COUNCIL LOCAL ===")
    while True:
        task = input("\nЗадача (exit для выхода): ").strip()
        if task.lower() == "exit":
            break
        if task:
            council(task)
