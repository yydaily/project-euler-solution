#include <iostream>

using namespace std;
using i64 = long long;

i64 solve() {
    const i64 p = 61;
    i64 modulus = 1;
    for (int i = 0; i < 10; ++i)
        modulus *= p;
    i64 s = 290797, result = 0, weight = 0, tail = 0;
    for (int i = 1; i <= 10000000; ++i) {
        s = s * s % 50515093;
        if (i < 10) {
            weight = weight * p + 1;
            result += s % p * weight;
        } else {
            tail += s % p;
        }
    }
    // (p - 1) * weight is -1 modulo p^10. Reduce before multiplying.
    weight = (modulus - 1) / (p - 1);
    result += tail % (p - 1) * weight - tail / (p - 1);
    return (result + modulus) % modulus;
}

int main() {
    cout << solve() << '\n';
}
