#include <iostream>
#include <algorithm>
#include <cmath>
#include <stdexcept>

using namespace std;
using i64 = long long;

i64 ceilRoot(i64 x) {
    i64 s = (i64) sqrt((double) x);
    return s * s < x ? s + 1 : s;
}

i64 signAt(i64 i, i64 inner, i64 outer) {
    i64 width = ceilRoot(outer - i*i) - ceilRoot(inner - i*i);
    return 1 - 2 * (width & 1);
}

i64 turns(i64 n) {
    if (n == 5) return 3;  // (3,3), (3,4), (4,3)
    i64 inner = (n - 1) * (n - 1), outer = n * n;
    if (n % 2 != 0) {
        // Row zero has odd weight. An even row certifies impossibility.
        for (i64 i = 1; i < n; ++i) {
            if (signAt(i, inner, outer) == 1) return 0;
        }
        throw logic_error("No parity obstruction");
    }

    i64 h = ceilRoot(inner / 2 + 1);
    i64 cells = 0, odd = 0, correction = 0;
    i64 prevLeft = h, prevSign = 0;
    for (i64 i = h; i < n; ++i) {
        i64 left = ceilRoot(inner - i*i);
        i64 right = ceilRoot(outer - i*i);
        i64 width = min(h, right) - left;
        i64 parity = (right - left) & 1;
        i64 sign = 1 - 2 * parity;
        // Each overlap identifies one low column of degree two.
        i64 overlap = min(h, right) - prevLeft;
        correction += 2 * overlap * (prevSign + sign) - sign * width;
        cells += width;
        odd += parity;
        prevLeft = left;
        prevSign = sign;
    }
    odd += 2 * h - cells;

    i64 corner = 0;
    for (i64 i = h; i*i + h*h < outer; ++i) {
        for (i64 j = h; i*i + j*j < outer; ++j) {
            corner += signAt(i, inner, outer) * signAt(j, inner, outer);
        }
    }
    return 2 * odd * (n - odd) + 2 * correction + corner;
}

i64 solve() {
    i64 total = 0;
    for (int i = 3; i <= 31; ++i) total += turns((1LL << i) - i);
    return total;
}

int main() {
    cout << solve() << '\n';
}
