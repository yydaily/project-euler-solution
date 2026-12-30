#include <iostream>
#include <vector>

bool possible(long long x, long long target) {
    if (x <= target) return x == target;
    if (x < 10*(target-9)) {
        // Only a cut immediately after the leading digit can still work.
        long long place = 1;
        while (10*place <= x) place *= 10;
        return x/place + x%place == target;
    }
    long long last = -1;
    for (long long scale = 10; scale <= x; scale *= 10) {
        long long prefix = x / scale, suffix = x % scale;
        if (suffix > target) break;
        if (suffix != last && prefix + suffix >= target && possible(prefix, target - suffix))
            return true;
        last = suffix;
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
