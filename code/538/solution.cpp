#include <iostream>
#include <vector>
#include <array>

int pop(int n) {
    return __builtin_popcount(n);
}

long long solve(int limit) {
    std::vector<long long> sides, power(24);

    power[0] = 1;
    for (int i = 1; i < 24; i++) power[i] = 3*power[i-1];
    std::array<unsigned long long, 3> best{};
    long long perimeter = 0, total = 0;
    for (int n = 1; n <= limit; n++) {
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
        total += perimeter;
    }
    return total;
}

int main() {
    std::cout << solve(3000000) << '\n';
}
