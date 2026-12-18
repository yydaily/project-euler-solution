#include <iostream>

using namespace std;
using i64 = long long;

i64 expected(i64 n) {
    i64 full = 1;
    int digits = 0;
    while (full <= n) {
        full *= 10;
        ++digits;
    }
    i64 total = full - digits + 1;
    for (i64 scale = 10; scale < full; scale *= 10) {
        if (n / (full / scale) == n % scale) total += scale;
    }
    return total;
}

i64 solve(i64 top, int end) {
    i64 total = 0;
    for (int i = 2; i < end; ++i) total += expected(top / i);
    return total;
}

int main() {
    cout << solve(10000000000000000LL, 1000000) << '\n';
}
