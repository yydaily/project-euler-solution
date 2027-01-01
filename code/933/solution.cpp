#include <iostream>
#include <vector>
#include <algorithm>
long long solve(int width, int height) {
    std::vector<std::vector<int>> grundy(width+1);
    grundy[1] = {0, 0};
    long long total = 0;
    int stable = 1;
    for (int w = 2; w <= width; ++w) {
        int bound = std::min(height, 2*stable);
        std::vector<std::vector<int>> pairs(w/2+1, std::vector<int>(bound+1));
        std::vector<int> start(w/2+1, bound);
        for (int i = 1; i <= w/2; ++i) {
            const auto& a = grundy[i];
            const auto& b = grundy[w-i];
            for (int j = 1; j <= bound; ++j)
                pairs[i][j] = a[std::min(j, int(a.size())-1)] ^ b[std::min(j, int(b.size())-1)];
            int t = bound;
            while (t > 1 && pairs[i][t] == pairs[i][t-1]) --t;
            start[i] = t;
        }

        std::vector<int> g(bound+1), seen(w*bound+1);
        long long wins = 0, fixedWins = 0;
        for (int h = 2; h <= bound; ++h) {
            wins = 0;
            for (int i = 1; i <= w/2; ++i) {
                const auto& row = pairs[i];
                int mult = (2*i == w) ? 1 : 2;
                int t = start[i];
                if (h >= 2*t) {
                    seen[0] = bound;
                    fixedWins += mult;
                    continue;
                }
                int first = std::max(1, h-t+1);
                if (h > t) {
                    int x = row[h-t] ^ row[t];
                    if (x < int(seen.size())) seen[x] = bound;
                    if (x == 0) fixedWins += 2*mult;
                }
                for (int j = first; j <= h/2; ++j) {
                    int x = row[j] ^ row[h-j];
                    if (x < int(seen.size())) seen[x] = std::max(seen[x], h);
                    if (x == 0) wins += mult * (2*j == h ? 1 : 2);
                }
            }
            wins += fixedWins;
            while (seen[g[h]] >= h) ++g[h];
            total += wins;
        }
        long long rest = height - bound;
        total += rest*wins + (w-1)*rest*(rest+1)/2;
        while (g.size() > 2 && g.back() == g[g.size()-2]) g.pop_back();
        stable = std::max(stable, int(g.size())-1);
        grundy[w] = g;
    }
    return total;
}

int main() {
    std::cout << solve(123, 1234567) << '\n';
}
