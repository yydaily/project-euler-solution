#include <iostream>

const long long mod = 1123581313;

struct Pair {
    long long a, b;
};

Pair multiply(Pair x, Pair y) {
    long long cross = x.b*y.b % mod;
    return {(x.a*y.a+cross) % mod, (x.a*y.b+x.b*y.a+3*cross) % mod};
}

Pair powers(Pair base, int k) {
    Pair prev = base, curr = base, sum = {0, 0};
    for (int i = 2; i <= k; ++i) {
        sum.a = (sum.a+curr.a) % mod;
        sum.b = (sum.b+curr.b) % mod;
        Pair next = multiply(prev, curr);
        prev = curr;
        curr = next;
    }
    return sum;
}

long long solve(int k) {
    return multiply(powers({0, 1}, k), powers({mod-1, 1}, k)).b;
}

int main() {
    std::cout << solve(50) << '\n';
}
