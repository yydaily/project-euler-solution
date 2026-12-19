#include <iostream>
#include <vector>

long long solve(int m) {
    std::vector<bool> used(m+2), diff(m+2), skew(3*m+3);
    int origin = 2*m;
    used[0] = diff[0] = skew[origin] = true;
    int gap = 1, positive = 1, negative = 1;
    long long total = 0;
    for (int x = 1; x <= m/2; ++x) {
        if (used[x]) continue;
        while (diff[gap]) ++gap;
        while (skew[origin+positive]) ++positive;
        while (skew[origin-negative]) ++negative;
        int y = x+gap;
        while (y <= m-x) {
            // Skip the entire occupied interval of y-2x around zero.
            if (y > 2*x-negative && y < 2*x+positive) {
                y = 2*x+positive;
                continue;
            }
            if (!used[y] && !diff[y-x] && !skew[origin+y-2*x] && !skew[origin+x-2*y]) {
                used[y] = diff[y-x] = true;
                skew[origin+y-2*x] = skew[origin+x-2*y] = true;
                total += x+y;
                break;
            }
            ++y;
        }
    }
    return total;
}

int main() {
    std::cout << solve(10000000) << '\n';
}
