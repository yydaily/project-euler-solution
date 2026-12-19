#include <iostream>
#include <vector>

int main() {
    int last = 10000000;
    int inf = 1000000000;
    std::vector<int> stack(last + 3);
    stack[0] = inf;
    int size = 1;
    long long s = 290797, sum = 0;
    for (int i = 0; i <= last + 1; i++) {
        int x = i <= last ? (int) (s % 64) + 1 : inf;
        s = s * s % 50515093;
        // The stack is decreasing. Remove a valley and join its sides.
        while (size >= 2 && stack[size - 1] <= x) {
            int y = stack[--size];
            int left = stack[--size];
            sum += (long long) y * y;
            x = left == inf || x == inf ? inf : left + x - y;
        }
        stack[size++] = x;
    }
    std::cout << (sum) << '\n';
}
