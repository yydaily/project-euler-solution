#include <iostream>
#include <vector>
int drifting(int n) {
    std::vector<int> next(n), degree(n);
    std::vector<char> used(n);
    for (long long x = 0; x < n; ++x) {
        next[x] = (x*x*x + x + 1) % n;
        ++degree[next[x]];
    }
    int count = 0;
    for (int start = 0; start < n; ++start) {
        int x = start;
        while (degree[x] == 0) {
            degree[x] = -1;
            int y = next[x];
            if (used[x] == 0 && used[y] == 0) {
                used[y] = 1;
                ++count;
            }
            --degree[y];
            x = y;
        }
    }
    // Cut each blocked cycle at an occupied vertex before handling free cycles.
    for (int pass = 0; pass < 2; ++pass) {
        for (int x = 0; x < n; ++x) {
            if (degree[x] <= 0 || (pass == 0 && used[x] == 0)) continue;
            int pending = 0;
            for (int y = x; degree[y] > 0; y = next[y]) {
                degree[y] = 0;
                if (used[y] != 0) pending = 0;
                else if (++pending == 2) {
                    ++count;
                    pending = 0;
                }
            }
        }
    }
    return count;
}

int solve() {
    int sum = 0;
    for (int n = 100001; n <= 100100; ++n) sum += drifting(n);
    return sum;
}

int main() {
    std::cout << solve() << '\n';
}
