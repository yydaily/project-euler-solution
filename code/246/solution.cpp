#include <algorithm>
#include <iostream>

using Int = long long;
constexpr Int A = 7500LL * 7500, B = A - 5000LL * 5000;

bool inside_outer(Int x, Int y) {
    // Fill in the ellipse so the outer boundary is monotone.
    Int trace = x * x + y * y - A - B;
    Int det = B * x * x + A * y * y - A * B;
    return trace <= 0 || trace * trace < 4 * det;
}

int main() {
    Int outer = 3 * 7500, inner = 7500, total = 0;
    for (Int x = 0; ; ++x) {
        while (outer >= 0 && !inside_outer(x, outer)) --outer;
        if (outer < 0) break;
        while (inner >= 0 && B * x * x + A * inner * inner > A * B) --inner;
        Int height = 2 * outer + 1 - std::max(0LL, 2 * inner + 1);
        total += x == 0 ? height : 2 * height;
    }
    std::cout << total << '\n';
}
