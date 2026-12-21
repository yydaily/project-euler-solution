#include <iostream>
#include <vector>
#include <iomanip>
#include <array>
#include <algorithm>

const int SIDE = 50515093;

long long solve(int t) {
    std::vector<std::array<int,4>> events(2*t);
    std::vector<int> ys(2*t+2);
    ys[1] = SIDE;
    long long s = 290797;
    int c[4];
    for (int i = 0; i < t; ++i) {
        for (int j = 0; j < 4; ++j) {
            c[j] = (int)s;
            s = s*s % SIDE;
        }
        int l = std::min(c[2],c[3]), r = std::max(c[2],c[3])+1;
        ys[2*i+2] = l;
        ys[2*i+3] = r;
        events[2*i] = {std::min(c[0],c[1]),l,r,1};
        events[2*i+1] = {std::max(c[0],c[1])+1,l,r,11};
    }
    std::sort(events.begin(), events.end());
    std::sort(ys.begin(), ys.end());
    int size = 0, base = 1;
    for (int y : ys)
        if (size == 0 || y != ys[size-1]) ys[size++] = y;
    while (base < size-1) base *= 2;
    std::vector<int> shift(2*base), counts(24*base);
    for (int i = 0; i < size-1; ++i) counts[12*(base+i)] = ys[i+1]-ys[i];
    for (int i = base-1; i > 0; --i) counts[12*i] = counts[24*i]+counts[24*i+12];

    long long total = 0;
    int prev = 0;
    for (const auto& e : events) {
        for (int k = 0; k < 12; ++k)
            total += (long long)(e[0]-prev)*counts[12+k]*((k+shift[1]+11)%12+1);
        prev = e[0];
        int left = base + (int)(std::lower_bound(ys.begin(),ys.begin()+size,e[1])-ys.begin());
        int right = base + (int)(std::lower_bound(ys.begin(),ys.begin()+size,e[2])-ys.begin());
        int a = left/2, b = (right-1)/2;
        while (left < right) {
            if (left%2 == 1) {
                shift[left] = (shift[left]+e[3])%12;
                ++left;
            }
            if (right%2 == 1) {
                --right;
                shift[right] = (shift[right]+e[3])%12;
            }
            left /= 2;
            right /= 2;
        }
        // A node stores its histogram before applying its own shift.
        for (; a > 0; a /= 2, b /= 2) {
            for (int j = 0; j < (a == b ? 1 : 2); ++j) {
                int node = j == 0 ? a : b;
                int u = 2*node, v = u+1;
                for (int k = 0; k < 12; ++k)
                    counts[12*node+k] = counts[12*u+(k+12-shift[u])%12]
                                      + counts[12*v+(k+12-shift[v])%12];
            }
        }
    }
    return total + (long long)(SIDE-prev)*12*SIDE;
}

int main() {
    std::cout << solve(100000) << '\n';
}
