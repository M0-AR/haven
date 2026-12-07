(() => {
  const bestKey = "haven_preview_quiz_best";
  const pathKey = "haven_preview_path";

  const readStore = (key, fallback) => {
    try {
      const raw = window.localStorage.getItem(key);
      return raw === null ? fallback : JSON.parse(raw);
    } catch {
      return fallback;
    }
  };

  const writeStore = (key, value) => {
    try {
      window.localStorage.setItem(key, JSON.stringify(value));
    } catch {
      /* Storage can be unavailable in private or embedded contexts. */
    }
  };

  const questionText = (question) => {
    const legend = question.querySelector(".quiz-question-title");
    const clone = legend.cloneNode(true);
    clone.querySelector("span")?.remove();
    return clone.textContent.trim();
  };

  const initQuiz = () => {
    const root = document.querySelector("[data-quiz]");
    if (!root) return;

    const questions = [...root.querySelectorAll("[data-question]")];
    if (!questions.length) return;

    const form = root.querySelector("[data-quiz-form]");
    const result = root.querySelector("[data-quiz-result]");
    const submit = root.querySelector("[data-quiz-submit]");
    const next = root.querySelector("[data-quiz-next]");
    const hint = root.querySelector("[data-quiz-hint]");
    const live = root.querySelector("[data-quiz-live]");
    const count = root.querySelector("[data-quiz-count]");
    const progressText = root.querySelector("[data-quiz-progress-text]");
    const meter = root.querySelector("[data-quiz-meter]");
    const bar = root.querySelector("[data-quiz-bar]");
    const bestEl = document.querySelector("[data-quiz-best]");
    const scoreEl = root.querySelector("[data-quiz-score]");
    const tierEl = root.querySelector("[data-quiz-tier]");
    const summaryEl = root.querySelector("[data-quiz-summary]");
    const reviewEl = root.querySelector("[data-quiz-review]");
    const retake = root.querySelector("[data-quiz-retake]");

    const savedBest = Number(readStore(bestKey, 0));
    let best = Number.isFinite(savedBest) ? savedBest : 0;
    let current = 0;
    let score = 0;
    let answered = 0;
    let answers = [];

    const renderBest = () => {
      if (!bestEl) return;
      bestEl.textContent = best > 0 ? `${best} / 10` : "—";
    };

    const updateProgress = () => {
      count.textContent = `Question ${current + 1} of ${questions.length}`;
      progressText.textContent = `${answered} answered`;
      meter.setAttribute("aria-valuenow", String(answered));
      bar.style.width = `${(answered / questions.length) * 100}%`;
    };

    const showQuestion = (index, moveFocus = false) => {
      questions.forEach((question, i) => {
        question.hidden = i !== index;
      });
      current = index;
      updateProgress();
      hint.textContent = "Select one answer, then submit.";
      submit.hidden = false;
      next.hidden = true;
      next.textContent = "Next question";
      if (moveFocus) {
        questions[index].querySelector(".quiz-question-title").focus({ preventScroll: true });
      }
    };

    const setFeedback = (question, isCorrect) => {
      const feedback = question.querySelector("[data-feedback]");
      const explanation = question.querySelector(".quiz-explanation");
      feedback.hidden = false;
      feedback.classList.toggle("is-wrong", !isCorrect);
      feedback.querySelector("[data-feedback-title]").textContent = isCorrect ? "Correct" : "Not quite";
      feedback.querySelector("[data-feedback-copy]").textContent = explanation.textContent.trim();
      live.textContent = `${isCorrect ? "Correct." : "Not quite."} ${explanation.textContent.trim()}`;
    };

    const submitAnswer = () => {
      const question = questions[current];
      const selected = question.querySelector("input[type='radio']:checked");
      if (!selected) {
        hint.textContent = "Choose one answer before submitting.";
        live.textContent = "Choose one answer before submitting.";
        question.querySelector("input[type='radio']")?.focus();
        return;
      }

      const correctValue = question.dataset.correct;
      const correctInput = question.querySelector(`input[value="${correctValue}"]`);
      const isCorrect = selected.value === correctValue;
      const selectedText = selected.closest(".quiz-option").querySelector(".quiz-option-text").textContent;
      const correctText = correctInput.closest(".quiz-option").querySelector(".quiz-option-text").textContent;

      answers.push({
        question: questionText(question),
        selected: selectedText,
        correct: correctText,
        isCorrect,
      });

      if (isCorrect) score += 1;
      answered += 1;

      question.querySelectorAll(".quiz-option").forEach((option) => {
        const input = option.querySelector("input");
        input.disabled = true;
        option.classList.add("is-locked");
        if (input.value === correctValue) option.classList.add("is-correct");
        if (!isCorrect && input === selected) option.classList.add("is-wrong");
      });

      setFeedback(question, isCorrect);
      submit.hidden = true;
      next.hidden = false;
      next.textContent = current === questions.length - 1 ? "See your result" : "Next question";
      hint.textContent = isCorrect ? "Correct. Keep going." : "Read the explanation, then keep going.";
      updateProgress();
      next.focus();
    };

    const finish = () => {
      form.hidden = true;
      result.hidden = false;

      let tier;
      let summary;
      if (score === 10) {
        tier = "Boundary keeper.";
        summary = "You could brief a customer tomorrow. You understand where detection runs, how policy decides and what the audit trail can prove.";
      } else if (score >= 8) {
        tier = "Policy engineer.";
        summary = "Strong grasp of the request path. Revisit the questions you missed, then try the console with a policy of your own.";
      } else if (score >= 6) {
        tier = "On the right track.";
        summary = "The shape is there. Read the five decisions again, then retake the quiz. The explanations are the useful part.";
      } else {
        tier = "Start with the request path.";
        summary = "The fastest fix is the five-decision tour above. Read it once, then come back. No memorisation required.";
      }

      scoreEl.textContent = String(score);
      tierEl.textContent = tier;
      summaryEl.textContent = summary;

      reviewEl.replaceChildren();
      answers.forEach((answer, index) => {
        const item = document.createElement("div");
        item.className = `quiz-review-item${answer.isCorrect ? "" : " is-miss"}`;

        const mark = document.createElement("span");
        mark.className = "quiz-review-mark";
        mark.setAttribute("aria-hidden", "true");
        mark.textContent = answer.isCorrect ? "OK" : "NO";

        const copy = document.createElement("span");
        const question = document.createElement("span");
        question.className = "quiz-review-q";
        question.textContent = `${index + 1}. ${answer.question}`;
        const response = document.createElement("span");
        response.className = "quiz-review-a";
        response.textContent = answer.isCorrect
          ? `Correct: ${answer.correct}`
          : `Your answer: ${answer.selected} · Correct: ${answer.correct}`;
        copy.append(question, response);
        item.append(mark, copy);
        reviewEl.append(item);
      });

      if (score > best) {
        best = score;
        writeStore(bestKey, best);
      }
      renderBest();

      live.textContent = `Quiz complete. ${score} out of ${questions.length}. ${tier} ${summary}`;
      tierEl.focus({ preventScroll: true });
    };

    const nextQuestion = () => {
      if (next.hidden) return;
      if (current === questions.length - 1) {
        finish();
        return;
      }
      showQuestion(current + 1, true);
    };

    const restart = () => {
      current = 0;
      score = 0;
      answered = 0;
      answers = [];

      questions.forEach((question) => {
        question.querySelectorAll("input[type='radio']").forEach((input) => {
          input.disabled = false;
          input.checked = false;
        });
        question.querySelectorAll(".quiz-option").forEach((option) => {
          option.classList.remove("is-correct", "is-wrong", "is-locked");
        });
        const feedback = question.querySelector("[data-feedback]");
        feedback.hidden = true;
        feedback.classList.remove("is-wrong");
      });

      result.hidden = true;
      form.hidden = false;
      showQuestion(0, true);
      live.textContent = "Quiz restarted.";
    };

    submit.addEventListener("click", submitAnswer);
    next.addEventListener("click", nextQuestion);
    retake.addEventListener("click", restart);

    form.addEventListener("submit", (event) => {
      event.preventDefault();
      if (!submit.hidden) {
        submitAnswer();
      } else {
        nextQuestion();
      }
    });

    renderBest();
    showQuestion(0);
  };

  const initPath = () => {
    const boxes = [...document.querySelectorAll("[data-path]")];
    if (!boxes.length) return;

    const countEl = document.querySelector("[data-path-count]");
    const meter = document.querySelector("[data-path-meter]");
    const bar = document.querySelector("[data-path-bar]");
    const reset = document.querySelector("[data-path-reset]");

    const saved = readStore(pathKey, []);
    const done = new Set(Array.isArray(saved) ? saved : []);
    boxes.forEach((box) => {
      box.checked = done.has(box.value);
    });

    const update = () => {
      const complete = boxes.filter((box) => box.checked).length;
      countEl.textContent = String(complete);
      meter.setAttribute("aria-valuenow", String(complete));
      bar.style.width = `${(complete / boxes.length) * 100}%`;
      reset.disabled = complete === 0;
    };

    const save = () => {
      writeStore(pathKey, boxes.filter((box) => box.checked).map((box) => box.value));
      update();
    };

    boxes.forEach((box) => box.addEventListener("change", save));

    reset.addEventListener("click", () => {
      boxes.forEach((box) => {
        box.checked = false;
      });
      save();
      boxes[0].focus();
    });

    update();
  };

  initQuiz();
  initPath();
})();
