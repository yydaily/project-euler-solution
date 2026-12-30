#include <cmath>
#include <iostream>
#include <vector>

struct Axis {
    int total, limit;
    std::vector<long long> freq;

    Axis(int n, bool triangular) {
        std::vector<int> lengths(static_cast<int>(std::sqrt(2*n))+1);
        int count = 0;
        for (int k = 1; ; k++) {
            int w = triangular ? k*(k+1)/2 : k*k;
            if (w > n) break;
            lengths[count++] = w;
        }
        // A mex is at most count, so every prefix XOR also fits in size.
        int size = 1;
        while (size <= count) size *= 2;
        std::vector<int> prefix(n+1), seen(size);
        freq.resize(size);
        int active = 0;
        for (int i = 1; i <= n; i++) {
            if (active < count && lengths[active] == i) ++active;
            int prev = prefix[i-1];
            for (int j = 0; j < active; j++)
                seen[prev ^ prefix[i-lengths[j]]] = i;
            int mex = 0;
            while (seen[mex] == i) mex++;
            prefix[i] = prev ^ mex;
        }
        for (int j = 0; j < count; j++)
            for (int i = lengths[j]; i <= n; i++)
                freq[prefix[i] ^ prefix[i-lengths[j]]]++;
        total = prefix[n];
        limit = size;
        while (limit > total+1 && freq[limit-1] == 0) limit--;
    }
};

using Table = std::vector<std::vector<int>>;

Table products(int rows, int cols) {
    Table p(rows, std::vector<int>(cols));
    for (int i = 1; i < rows; i++) {
        for (int j = 1; j < cols; j++) {
            if ((i & (i-1)) != 0) {
                p[i][j] = p[i & -i][j] ^ p[i & (i-1)][j];
            } else if ((j & (j-1)) != 0) {
                p[i][j] = p[i][j & -j] ^ p[i][j & (j-1)];
            } else {
                // Only pairs of basis bits require a mex.
                std::vector<char> seen(i*j+1);
                for (int a = 0; a < i; a++)
                    for (int b = 0; b < j; b++) {
                        int v = p[a][j] ^ p[i][b] ^ p[a][b];
                        if (v <= i*j) seen[v] = true;
                    }
                while (seen[p[i][j]]) p[i][j]++;
            }
        }
    }
    return p;
}

long long solve(int n) {
    Axis x(n, false), y(n, true);
    auto p = products(x.limit, y.limit);
    int target = p[x.total][y.total];
    long long answer = 0;
    for (int i = 1; i < x.limit; i++)
        for (int j = 1; j < y.limit; j++)
            if (p[i][j] == target) answer += x.freq[i]*y.freq[j];
    return answer;
}

int main() {
    std::cout << solve(1000000) << '\n';
}
