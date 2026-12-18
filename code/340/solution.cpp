#include <iostream>
#include <iomanip>

using namespace std;
using i64 = long long;

const i64 MOD = 1000000000;

i64 power(int base, int exponent) {
    i64 value = 1;
    for (int i = 0; i < exponent; ++i) value *= base;
    return value;
}

i64 triangle(i64 n) {
    // Divide before reducing modulo the even modulus.
    if (n % 2 == 0) return (n / 2 % MOD) * ((n + 1) % MOD) % MOD;
    return (n % MOD) * ((n + 1) / 2 % MOD) % MOD;
}

i64 solve(i64 a, i64 b, i64 c) {
    i64 q = b / a, r = b % a;
    i64 floors = ((a % MOD) * triangle(q - 1) + (q % MOD) * ((r + 1) % MOD)) % MOD;
    i64 constant = 4 * (a - c) % MOD;
    i64 step = (4 * a - 3 * c) % MOD;
    return (triangle(b) + constant * ((b + 1) % MOD) + step * floors) % MOD;
}

int main() {
    cout << setfill('0') << setw(9) << solve(power(21, 7), power(7, 21), power(12, 7)) << '\n';
}
