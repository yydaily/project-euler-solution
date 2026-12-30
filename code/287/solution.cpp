#include <iostream>
#include <algorithm>
#include <cmath>

using namespace std;
using i64 = long long;

i64 length(int n) {
    const i64 radius = 1LL << (n - 1);
    const i64 square = radius * radius;
    const i64 diag = (i64) sqrt(square / 2);
    // Root plus the 2*radius - 1 mixed 2-by-2 blocks, when present.
    i64 splits = n >= 2 ? 2 * radius : 1;
    for (i64 side = 4; side <= radius; side *= 2) {
        auto height = [&](i64 x) { return (i64) sqrt(square - x * x); };
        auto near = [&](i64 h) {
            return min(radius / side, h / side + 1) + (h + side - 1) / side;
        };
        auto far = [&](i64 h) { return h / side + (h + 1) / side; };

        // Count corner pairs with x <= diag. Multiples of side share one height.
        i64 low = 0;
        for (i64 x = 0; x <= diag; x += side) {
            i64 h = height(x);
            low += near(h);
            if (x) low -= far(h);
            if (x + 1 <= diag) low += near(height(x + 1));
            if (x + side - 1 <= diag) low -= far(height(x + side - 1));
        }
        // Reflect across the diagonal and remove the doubly counted squares.
        i64 a = near(diag), b = far(diag);
        splits += 2 * low - a * a + b * b;
    }
    return 7 * splits + 2;
}

int main() {
    cout << length(24) << '\n';
}
