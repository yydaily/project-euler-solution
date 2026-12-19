#include <iostream>
#include <vector>
#include <unordered_map>

const int MOD = 1000000007;
int inf;
long long length;
std::unordered_map<long long, long long> memo;

long long count(long long left, int budget, int a, int b, int need) {
    if (left < need) return 0;
    if (b == 0) return (left-need+1)%MOD;
    // At most budget+2 more steps before the tail becomes increasing.
    long long key = ((((length-left)*64+budget)*64+a)*64+b)*64+need;
    if (memo.count(key)) return memo[key];
    long long total = need == 0 ? 1 : 0;
    for (int i = 0; i <= budget && i <= b && i < left; ++i) {
        int upper = i >= a ? i : (b == inf ? inf : b-1);
        total += count(left-1, budget-i, i < a ? i : a, upper, i > need-1 ? i : need-1);
    }
    total %= MOD;
    memo[key] = total;
    return total;
}

long long solve(long long n, int m) {
    length = n;
    inf = m+1;
    memo.clear();
    return count(n, m, inf, inf, 0);
}

int main() {
    std::cout << solve(1000000000000000000LL, 40) << '\n';
}
