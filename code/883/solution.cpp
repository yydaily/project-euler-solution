#include <iostream>
#include <vector>
using Int = long long;

Int sector(Int limit) {
    Int x = 1;
    while (x*x <= limit) ++x;
    Int y = x-1, count = 0;
    for (Int i = 1; i < x; ++i) {
        while (i*i + i*y + y*y > limit) --y;
        count += y + 1;
    }
    return count;
}

Int solve(int n) {
    std::vector<int> weights(n+1, 1);
    for (int p = 2; p <= n; ++p) {
        if (weights[p] == 1)
            for (int j = p; j <= n; j += p) weights[j] *= 2;
    }

    Int square = (Int)n*n;
    Int total = sector(square);
    for (int i = 2; i <= n; ++i) {
        Int limit = square / ((Int)i*i);
        if (i % 3 != 1) limit /= 3;
        total += 3 * weights[i] * sector(limit);
    }
    return 2 * total;
}

int main() {
    std::cout << solve(2000000) << '\n';
}
