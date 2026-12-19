#include <iostream>
#include <vector>

int main() {
    int n = 100, mod = 1000000033;
    std::vector<std::vector<int>> choose(n + 1, std::vector<int>(n + 1));
    std::vector<std::vector<int>> connected(n + 1, std::vector<int>(n + 1));
    std::vector<int> pow2(n * n + 1);
    pow2[0] = 1;
    for (int i = 1; i <= n * n; i++) pow2[i] = 2 * pow2[i - 1] % mod;
    for (int i = 0; i <= n; i++) {
        choose[i][0] = choose[i][i] = 1;
        for (int j = 1; j < i; j++)
            choose[i][j] = (choose[i - 1][j] + choose[i - 1][j - 1]) % mod;
    }

    long long sum = 0;
    connected[1][0] = 1;
    for (int m = 1; m <= n; m++) {
        for (int k = 1; k <= m; k++) {
            long long value = pow2[m * k];
            // Subtract each proper component containing the first row.
            for (int i = 1; i <= m; i++) {
                for (int j = 0; j <= k; j++) {
                    if (i == m && j == k) continue;
                    long long ways = (long long) choose[m - 1][i - 1] * choose[k][j] % mod;
                    ways = ways * connected[i][j] % mod;
                    value -= ways * pow2[(m - i) * (k - j)] % mod;
                }
            }
            int r = (int) ((value % mod + mod) % mod);
            connected[m][k] = connected[k][m] = r;
            sum += m == k ? r : 2 * r;
        }
    }
    std::cout << (sum % mod) << '\n';
}
