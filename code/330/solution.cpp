#include <iostream>

using namespace std;
using i64 = long long;

i64 power(i64 a, int n, int p) {
    i64 value = 1;
    while (n > 0) {
        if (n % 2 == 1) value = value * a % p;
        a = a * a % p;
        n /= 2;
    }
    return value;
}

i64 residue(int n, int p) {
    i64 factorial = 1;
    for (int i = 1; i <= n && i <= p; ++i) factorial = factorial * i % p;
    // Evaluate both polynomial sums by Horner's rule.
    int r = n % p;
    i64 result = 0;
    for (int k = 0; k < p; ++k) {
        i64 falling = 1, value = 1;
        for (int i = 0; i < r; ++i) {
            falling = falling * (n - i) % p;
            value = (value * k + falling) % p;
        }
        result = (2 * result + value * power(k, n - r, p)) % p;
    }
    return (factorial - result + p) % p;
}

i64 solve(int n) {
    i64 result = 0, modulus = 1;
    for (int p : {7, 11, 73, 101, 137}) {
        i64 delta = (residue(n, p) - result % p + p) * power(modulus % p, p - 2, p) % p;
        result += delta * modulus;
        modulus *= p;
    }
    return result;
}

int main() {
    cout << solve(1000000000) << '\n';
}
