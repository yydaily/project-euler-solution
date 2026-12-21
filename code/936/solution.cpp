#include <iostream>
#include <vector>
long long solve(int n) {
    // table[d][s][j] counts multisets of j branches with s vertices in total.
    std::vector<std::vector<std::vector<long long>>> table(n, std::vector<std::vector<long long>>(n, std::vector<long long>(n)));
    std::vector<std::vector<long long>> branch(n+1, std::vector<long long>(n));
    std::vector<long long> count(n+1);
    for (int d = 1; d < n; ++d) table[d][0][0] = 1;
    long long answer = 0;
    for (int size = 1; size <= n; ++size) {
        long long rooted = 0;
        for (int d = 1; d < n; ++d) {
            rooted += table[d][size-1][d];
            branch[size][d] = table[d][size-1][d-1];
            count[size] += branch[size][d];
        }

        long long oriented = 0;
        for (int a = 1; a < size; ++a) {
            int b = size-a;
            for (int d = 1; d < n; ++d)
                oriented += branch[a][d] * (count[b]-branch[b][d]);
        }
        if (size >= 3) answer += rooted - oriented/2;

        for (int d = 1; d < n; ++d) {
            long long types = count[size] - branch[size][d];
            if (types == 0) continue;
            for (int s = n-size-1; s >= 0; --s) {
                for (int j = 0; j <= s && j < d; ++j) {
                    long long old = table[d][s][j];
                    if (old == 0) continue;
                    long long ways = 1;
                    for (int k = 1; j+k <= d && s+k*size < n; ++k) {
                        ways = ways*(types+k-1)/k;
                        table[d][s+k*size][j+k] += old*ways;
                    }
                }
            }
        }
    }
    return answer;
}

int main() {
    std::cout << solve(50) << '\n';
}
