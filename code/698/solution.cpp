#include <iostream>
#include <vector>

const int MOD = 123123123;

bool valid(int n) {
    if (n == 1) return true;
    int freq[3]{};
    for (; n > 0; n /= 10) {
        int d = n%10;
        if (d < 1 || d > 3) return false;
        ++freq[d-1];
    }
    for (int f : freq)
        if (f > 0 && !valid(f)) return false;
    return true;
}

long long solve(long long rank) {
    std::vector<bool> allowed{true};
    std::vector<std::vector<long long>> choose{{1}};
    int used[3]{};
    for (int length = 1; ; ++length) {
        allowed.push_back(valid(length));
        choose.emplace_back(length+1, 1);
        for (int i = 1; i < length; ++i)
            choose[length][i] = choose[length-1][i-1] + choose[length-1][i];

        auto count = [&]() {
            int n = length-used[0]-used[1]-used[2];
            long long total = 0;
            for (int i = 0; i <= n; ++i) {
                if (!allowed[used[0]+i]) continue;
                for (int j = 0; j <= n-i; ++j) {
                    if (!allowed[used[1]+j] || !allowed[used[2]+n-i-j]) continue;
                    long long a = choose[n][i], b = choose[n-i][j];
                    if (a > (rank-total-1)/b) return rank;
                    total += a*b;
                }
            }
            return total;
        };
        long long size = count();
        if (rank > size) {
            rank -= size;
            continue;
        }
        long long ans = 0;
        for (int pos = 0; pos < length; ++pos) {
            for (int d = 0; d < 3; ++d) {
                ++used[d];
                size = count();
                if (rank <= size) {
                    ans = (10*ans+d+1)%MOD;
                    break;
                }
                rank -= size;
                --used[d];
            }
        }
        return ans;
    }
}

int main() {
    std::cout << solve(111111111111222333LL) << '\n';
}
