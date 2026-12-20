#include <iostream>
#include <vector>

bool possible(long long x, long long target) {
    if (x <= target) return x == target;
    for (long long scale = 10; scale <= x; scale *= 10) {
        long long prefix = x / scale, suffix = x % scale;
        if (suffix > target) break;
        if (prefix + suffix >= target && possible(prefix, target - suffix))
            return true;
    }
    return false;
}

long long solve(long long limit) {
    long long total = 0;
    for (long long start = 9; start <= limit; start += 9) {
        for (long long root = start; root <= start + 1 && root <= limit; ++root) {
            if (possible(root * root, root)) total += root * root;
        }
    }
    return total;
}

int main() {
    std::cout << solve(1000000) << '\n';
}
