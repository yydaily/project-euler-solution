#include <iostream>

using Int = long long;

Int fib(int n) {
    Int a = 0, b = 1;
    for (int i = 0; i < n; ++i) {
        Int next = a+b;
        a = b;
        b = next;
    }
    return a;
}

// The only maximal proper divisors of 120 are 60, 40 and 24.
Int contribution(Int d) {
    if (d >= 1000000000 || fib(30)%d == 0 || fib(20)%d == 0 || fib(12)%d == 0)
        return 0;
    return d;
}

Int solve() {
    Int target = fib(60), total = 0;
    for (Int d = 1; d*d <= target; ++d) {
        if (target%d != 0) continue;
        total += contribution(d);
        if (d*d != target) total += contribution(target/d);
    }
    return total;
}

int main() {
    std::cout << solve() << '\n';
}
