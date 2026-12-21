#include <iostream>
#include <vector>
#include <iomanip>

std::vector<long long> multiply(const std::vector<long long>& a, const std::vector<long long>& b) {
    int n = (int)a.size();
    std::vector<long long> c(n);
    for (int i = 0; i < n; ++i)
        for (int j = 0; i+j < n; ++j) c[i+j] += a[i]*b[j];
    return c;
}

long long solve(int n, int m) {
    int x[] = {1,0,-1,-1,0,1};
    int y[] = {0,1,1,0,-1,-1};
    std::vector<std::vector<long long>> groups(25, std::vector<long long>(m+1));
    for (int mask = 0; mask < 64; ++mask) {
        int u = 0, v = 0, count = 0;
        for (int i = 0; i < 6; ++i) {
            if ((mask >> i & 1) == 0) continue;
            u += x[i];
            v += y[i];
            ++count;
        }
        if (count <= m) ++groups[(u+2)*5+v+2][count];
    }
    int size = 6;
    auto block = groups[12];
    if (n % 5 == 0) {
        size = 30;
        block.assign(m+1, 0);
        for (const auto& poly : groups) {
            auto square = multiply(poly, poly);
            auto fifth = multiply(multiply(square, square), poly);
            for (int j = 0; j <= m; ++j) block[j] += fifth[j];
        }
    }
    std::vector<long long> result(m+1);
    result[0] = 1;
    for (int i = 0; i < n/size; ++i) result = multiply(result, block);
    return result[m];
}

int main() {
    std::cout << solve(360, 20) << '\n';
}
