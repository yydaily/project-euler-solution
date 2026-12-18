#include <iostream>

using namespace std;
using i64 = long long;

const i64 MOD = 40353607;  // 7^9

i64 geometric(i64 base, i64 count) {
    i64 total = 0, block = 1, factor = base;
    while (count > 0) {
        if (count % 2 == 1) total = (total * factor + block) % MOD;
        block = block * (factor + 1) % MOD;
        factor = factor * factor % MOD;
        count /= 2;
    }
    return total;
}

i64 solve(i64 last) {
    i64 count = last + 1;
    return (geometric(4, count) - geometric(3, count) + 2 * geometric(2, count) + MOD) % MOD;
}

int main() {
    cout << solve(1000000000000000000LL) << '\n';
}
