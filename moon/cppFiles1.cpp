#include <graphics.h>
#include <conio.h>

int main() {
    int gd = DETECT, gm;
    initgraph(&gd, &gm, (char*)"");

    int x = getmaxx() / 2;
    int y = getmaxy() / 2;
    int radius = 100;

    setcolor(RED);                   // outline color
    setfillstyle(SOLID_FILL, RED);   // fill color
    circle(x, y, radius);
    floodfill(x, y, RED);            // fill the inside

    getch();
    closegraph();
    return 0;
}
