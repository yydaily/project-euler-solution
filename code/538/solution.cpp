#include <iostream>
#include <vector>
#include <array>
#include <map>

int pop(int n) {
    return __builtin_popcount(n);
}

long long solve(int limit) {
    std::vector<long long> sides, power(24);

    power[0] = 1;
    for (int i = 1; i < 24; i++) power[i] = 3*power[i-1];
    std::array<unsigned long long, 3> best{};
    long long perimeter = 0, total = 0;
    // Equal low-bit states give the same side for any common high bits.
    std::vector<int> prefixes{0};
    for (int bit = 1; bit <= limit; bit *= 2) {
        std::map<std::array<int, 5>, int> counts;
        std::vector<int> kept;
        for (int high : {0, bit}) {
            for (int low : prefixes) {
                int n = low+high;
                if (n > limit) break;
                std::array<int, 5> key{pop(n), pop(3*n), pop(n+1), 3*n/(2*bit), (n+1)/(2*bit)};
                if (++counts[key] <= 4) kept.push_back(n);
            }
        }
        prefixes.swap(kept);
    }

    int previous = 1;
    for (int n : prefixes) {
        if (!n) continue;
        total += (n-previous)*perimeter;
        previous = n;
        long long x = (1LL << pop(3*n))+power[pop(n)]+pop(n+1);
        int i = 0, hi = sides.size();
        while (i < hi) {
            int mid = (i+hi)/2;
            if (sides[mid] < x) i = mid+1;
            else hi = mid;
        }
        if (i+3 >= (int)sides.size() || sides[i+3] != x) {
            sides.insert(sides.begin()+i, x);
            for (int j = i < 3 ? 0 : i-3; j <= i && j+3 < (int)sides.size(); j++) {
                long long p = 0;
                for (int k = j; k < j+4; k++) p += sides[k];
                if (p <= 2*sides[j+3]) continue;
                // Exact product of the four factors in 16 times the squared area.
                std::array<unsigned long long, 3> score{0,0,1};
                for (int k = j; k < j+4; k++) {
                    long long factor = p-2*sides[k];
                    unsigned __int128 carry = 0;
                    for (int h = 2; h >= 0; h--) {
                        carry += (unsigned __int128)score[h]*factor;
                        score[h] = (unsigned long long)carry;
                        carry >>= 64;
                    }
                }
                int cmp = score > best ? 1 : (score == best ? 0 : -1);
                if (cmp > 0 || (cmp == 0 && p > perimeter)) {
                    best = score;
                    perimeter = p;
                }
            }
        }
    }
    return total+(limit-previous+1)*perimeter;
}

int main() {
    std::cout << solve(3000000) << '\n';
}
