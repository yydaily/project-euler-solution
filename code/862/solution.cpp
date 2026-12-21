#include <iostream>
#include <vector>
long long solve(int n) {
    std::vector<std::vector<long long>> choose(n+1, std::vector<long long>(n+1));
    for (int i = 0; i <= n; ++i) {
        choose[i][0] = 1;
        for (int j = 1; j <= i; ++j)
            choose[i][j] = choose[i-1][j-1]+choose[i-1][j];
    }
    std::vector<long long> single(n+1), pairs(n+1);
    single[0] = 1;
    // Add the nonzero digits first, then insert zeros away from the front.
    for (int digit = 1; digit <= 10; ++digit) {
        for (int len = n; len >= 1; --len) {
            int slots = digit == 10 ? len-1 : len;
            for (int add = 1; add <= slots; ++add) {
                long long t = choose[slots][add];
                pairs[len] += t*t*pairs[len-add]+t*(t-1)/2*single[len-add];
                single[len] += t*single[len-add];
            }
        }
    }
    return pairs[n];
}

int main() {
    std::cout << solve(12) << '\n';
}
