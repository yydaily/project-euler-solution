#include <iostream>
#include <vector>
#include <iomanip>
#include <algorithm>

double solve(int days, int gap, int group) {
    int size = 1;
    for (int i = 0; i < gap; ++i) size *= group;
    std::vector<int> used(size), index(size);
    int states = 0;
    for (int s = 0; s < size; ++s) {
        used[s] = used[s/group] + s%group;
        if (used[s] < group) index[s] = states++;
    }
    std::vector<int> from(states*group), to(states*group), add(states*group);
    int edges = 0;
    for (int s = 0; s < size; ++s) {
        for (int t = 0; t+used[s] < group; ++t) {
            from[edges] = index[s];
            to[edges] = index[(s*group+t)%size];
            add[edges++] = t;
        }
    }

    int width = days*(group-1)/(gap+1) + 1;
    std::vector<std::vector<double>> weight(group, std::vector<double>(width));
    for (int k = 0; k < width; ++k) {
        weight[0][k] = 1;
        for (int t = 1; t < group; ++t)
            weight[t][k] = weight[t-1][k]*(k+t)/(t*days);
    }

    std::vector<double> current(states*width), next(states*width);
    double total = 0;
    for (int start = 0; start < states; ++start) {
        std::fill(current.begin(), current.end(), 0);
        current[start*width] = 1;
        for (int day = 0; day < days; ++day) {
            std::fill(next.begin(), next.end(), 0);
            for (int e = 0; e < edges; ++e) {
                int i = from[e]*width, j = to[e]*width, t = add[e];
                for (int k = 0; k+t < width; ++k)
                    next[j+k+t] += current[i+k]*weight[t][k];
            }
            current.swap(next);
        }
        // Equal initial and final states enforce the year boundary.
        for (int k = 0; k < width; ++k) total += current[start*width+k];
    }
    return total;
}

int main() {
    std::cout << std::fixed << std::setprecision(8) << solve(365, 7, 4) << '\n';
}
