#include <iostream>
#include <vector>
#include <iomanip>
#include <algorithm>
#include <unordered_map>

double solve(int w, int h) {
    // Three bits per label, six per size and six for the largest area.
    std::unordered_map<long long, long long> states;
    states[0] = 1;
    int labels[7], size[9] = {}, rename[9];
    for (int cell = 0; cell < w*h; ++cell) {
        int col = cell%w;
        std::unordered_map<long long, long long> next;
        for (auto [key, count] : states) {

            int best = (int)(key & 63);
            long long data = key >> 6;
            for (int i = 0; i < w; ++i) {
                labels[i] = (int)(data & 7);
                data >>= 3;
            }
            for (int i = 1; i <= 5; ++i) {
                size[i] = (int)(data & 63);
                data >>= 6;
            }
            int up = labels[col], left = col == 0 ? 0 : labels[col-1];
            // On the last row the previous cell has no future neighbor.
            if (cell >= w*(h-1) && col > 0) labels[col-1] = 0;
            for (int black = 0; black <= 1; ++black) {
                labels[col] = 0;
                if (black != 0) {
                    int a = up != 0 ? up : (left != 0 ? left : 8);
                    if (a == 8) size[a] = 0;
                    if (left != 0 && up != 0 && left != up) {
                        size[a] += size[left];
                        for (int i = 0; i < w; ++i)
                            if (labels[i] == left) labels[i] = a;
                    }
                    labels[col] = a;
                    best = std::max(best, ++size[a]);
                }

                if (cell+1 == w*h) labels[col] = 0;
                // Canonicalize component IDs before merging equal states.
                std::fill(rename, rename+9, 0);
                int used = 0;
                long long code = best;
                for (int i = 0; i < w; ++i) {
                    int a = labels[i];
                    if (a != 0 && rename[a] == 0) {
                        code |= (long long)size[a] << (6+3*w+6*used);
                        rename[a] = ++used;
                    }
                    code |= (long long)rename[a] << (6+3*i);
                }
                next[code] += count;
            }
        }
        states.swap(next);
    }
    long long total = 0;
    for (auto [key, count] : states)
        total += (key & 63)*count;
    return (double)total/(1LL << (w*h));
}

int main() {
    std::cout << std::fixed << std::setprecision(8) << solve(7, 7) << '\n';
}
