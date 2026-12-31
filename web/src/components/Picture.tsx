import type { FC } from "react";

export type PictureFiles = { src: string; srcSet?: string };

type PictureProps = { files: PictureFiles; alt: string; width: number; height: number };

const Picture: FC<PictureProps> = ({ files, alt, width, height }) => (
  <img
    src={files.src}
    srcSet={files.srcSet}
    sizes={`${width}px`}
    alt={alt}
    width={width}
    height={height}
  />
);

export default Picture;
