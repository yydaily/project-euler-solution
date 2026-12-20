#include <iostream>
#include <vector>

long long search(long long x, long long y, int r, int s) {
    if (x == y) return r + s == 0 ? x : 0;
    if (((x + r) << s) < (y << r) + s || ((y + s) << r) < (x << s) + r)
        return 0;
    if (r > 0) {
        long long result = search(x + 1, 2 * y, r - 1, s);
        if (result != 0) return result;
    }
    return s > 0 ? search(2 * x, y + 1, r, s - 1) : 0;
}

long long solve() {
    // Equal counts are necessary at the lengths searched here.
    for (int k = 46; k <= 55; ++k) {
        long long result = search(45, 90, k, k);
        if (result != 0) return result;
    }
    return 0;
}

int main() {
    std::cout << solve() << '\n';
}
