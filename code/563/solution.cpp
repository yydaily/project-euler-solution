#include <iostream>
#include <vector>
#include <algorithm>
#include <stdexcept>

long long solve(int target, int bound) {
    std::vector<long long> sides{1};

    for (int p : {2, 3, 5, 7, 11, 13, 17, 19, 23}) {
        for (int i = 0; i < (int)sides.size(); ++i) {
            long long a = sides[i]*p;
            if (10*a <= 11*bound) sides.push_back(a);
        }
    }
    std::sort(sides.begin(), sides.end());
    std::vector<long long> best(target+1);
    std::vector<long long> areas;
    int size = sides.size();
    for (long long hi = bound; hi > 0; hi = hi*10/11) {
        long long lo = hi*10/11;
        int count = 0;
        // Count only products in (lo^2, hi^2] to bound working memory.
        for (int i = 0; i < size; ++i) {
            long long a = sides[i];
            if (a > hi) break;
            if (11*a <= 10*lo) continue;
            for (int j = i; j < size; ++j) {
                long long b = sides[j];
                if (10*b > 11*a || a*b > hi*hi) break;
                if (a*b <= lo*lo) continue;
                if (count == (int)areas.size()) areas.resize(2*count+1);
                areas[count++] = a*b;
            }
        }
        std::sort(areas.begin(), areas.begin()+count);
        for (int i = count-1; i >= 0; ) {
            int end = i;
            while (i >= 0 && areas[i] == areas[end]) --i;
            int k = end-i;
            if (k <= target) best[k] = areas[end];
        }
    }
    long long total = 0;
    for (int k = 2; k <= target; k++) {
        if (best[k] == 0) throw std::logic_error("increase bound");
        total += best[k];
    }
    return total;
}

int main() {
    std::cout << solve(100, 50000000) << '\n';
}
