# ❓ Doubt 06: Why Does Go Return `error` and Use `if err != nil`?

---

## 1. The Short Answer

* **Java & JavaScript** use **Exceptions** (`try`, `catch`, `throw`).
* **Go** treats errors as **Normal Return Values**.

In Go, there is **no `try / catch`**. Instead, any function that can fail returns two things:
1. The **data** you asked for
2. An **`error`** (which is `nil` if everything went well)

```go
student, err := repo.GetByID(ctx, id)
if err != nil {
    // An error happened! Handle it right here.
    return nil, err
}
// If we reach here, student is guaranteed to be valid!
```

---

## 2. What Does `nil` Mean?

In Go, `nil` represents the absence of a value (similar to `null` in Java or `null`/`undefined` in JavaScript).

* `error` in Go is an interface.
* If **no error occurred**, the function returns `nil` for the error.
* If **an error did occur**, the function returns an error object, so `err != nil` evaluates to `true`.

```
err == nil  -->  "Everything went fine! Proceed."
err != nil  -->  "Something went wrong! Stop or handle it."
```

---

## 3. Why Did Go Creators Choose This Over `try / catch`?

### Problem with Exceptions in Java / JavaScript:
In Java or JavaScript:
```javascript
// JavaScript / Java:
try {
    const user = getUser(id);     // Could this throw an error? You can't tell!
    const order = getOrder(user);  // What if this throws? Where does it go?
    chargeCreditCard(order);       // Invisible jump out of the function!
} catch (e) {
    // Catches ALL errors together. Which line failed? Nobody knows.
}
```
Exceptions create **invisible control flow**:
- An exception can jump over 10 functions and crash the server if someone forgot a `try / catch`.
- You cannot tell by looking at a function signature whether it might throw or what it might throw.

---

### The Go Philosophy: "Errors Are Values"
In Go:
```go
user, err := getUser(id)
if err != nil {
    return fmt.Errorf("failed to get user: %w", err)
}

order, err := getOrder(user)
if err != nil {
    return fmt.Errorf("failed to get order: %w", err)
}

err = chargeCreditCard(order)
if err != nil {
    return fmt.Errorf("payment failed: %w", err)
}
```

### Why this is better in production:
1. **Explicit & Predictable**: You can read Go code from top to bottom like a book. There are no sudden magical jumps.
2. **You Cannot Accidentally Forget an Error**: If a function returns `(Student, error)`, you *must* assign both variables. The compiler will give an error if you declare `err` and don't use it!
3. **No Performance Penalty**: Throwing an exception in Java/C++ is slow because the runtime has to freeze the thread and capture the entire OS stack trace. In Go, returning an error is as cheap as returning a regular integer.
4. **Fine-Grained Recovery**: You can handle different failures differently (e.g. retry if database is busy, return 404 if not found, return 400 if validation failed) right where it happened.

---

## 4. How Error Wrapping Works (`%w`)

In modern Go (1.13+), when passing an error up the chain, you wrap it using `fmt.Errorf`:

```go
if err := repo.Create(ctx, student); err != nil {
    // %w wraps the original error, preserving the root cause!
    return fmt.Errorf("student service create failed: %w", err)
}
```

And in your handler, you can check the specific type using `errors.Is`:
```go
if errors.Is(err, domain.ErrNotFound) {
    WriteError(w, r, http.StatusNotFound, "NOT_FOUND", "Student not found")
}
```

---

## 5. Summary Mental Model

Think of `(data, error)` like ordering a package online:
* If the delivery succeeds, you receive your **package (`data`)** and a blank receipt (`err == nil`).
* If the delivery fails, you get **no package (`data == nil`)** and an apology letter explaining what broke (`err != nil`).
