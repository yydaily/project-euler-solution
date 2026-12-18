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
    i64 result = 1;
    for (int i = 1; i <= n && i <= p; ++i) result = result * i % p;
    for (int k = 0; k < p; ++k) {
        // All falling factorials after i = n mod p vanish.
        i64 falling = 1, value = 0;
        for (int i = 0; i <= n % p; ++i) {
            value += falling * power(k, n - i, p);
            falling = falling * (n - i) % p;
        }
        result -= power(2, p - 1 - k, p) * value;
    }
    return (result % p + p) % p;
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
