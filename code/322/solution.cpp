#include <iostream>
#include <algorithm>
#include <vector>

using namespace std;
using i64 = long long;

i64 noCarry(i64 limit, i64 n, int base) {
    i64 count = 0, ways = 1;
    while (limit > 0) {
        i64 digit = limit % base, choices = base - n % base;
        count = min(digit, choices) * ways + (digit < choices ? count : 0);
        ways *= choices;
        limit /= base;
        n /= base;
    }
    return count;
}

vector<i64> residues(i64 n, int base, int digits) {
    vector<i64> values = {0};
    i64 place = 1;
    for (int i = 0; i < digits; ++i) {
        int size = (int) values.size();
        for (int d = 1; d < base - n % base; ++d) {
            for (int j = 0; j < size; ++j) values.push_back(values[j] + d * place);
        }
        n /= base;
        place *= base;
    }
    return values;
}

bool compatible(i64 a, i64 b) {
    while (b > 0) {
        if (a % 5 + b % 5 >= 5) return false;
        a /= 5;
        b /= 5;
    }
    return true;
}

i64 solve(int digits, i64 n) {
    i64 two = 1, five = 1;
    for (int i = 0; i < digits; ++i) {
        two *= 2;
        five *= 5;
    }
    i64 limit = two * five - n;
    i64 inv = 1;
    while (inv * five % two != 1) inv += 2;
    auto binary = residues(n, 2, digits);
    i64 both = 0;
    for (i64 a : residues(n, 5, digits)) {
        for (i64 b : binary) {
            // CRT gives exactly one candidate below 10^digits.
            i64 t = (b - a % two + two) * inv % two;
            i64 x = a + five * t;
            if (x < limit && (x & n) == 0 && compatible(t, n / five)) ++both;
        }
    }
    return limit - noCarry(limit, n, 2) - noCarry(limit, n, 5) + both;
}

int main() {
    cout << solve(18, 1000000000000LL - 10) << '\n';
}
