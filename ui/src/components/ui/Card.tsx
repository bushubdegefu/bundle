import React from 'react'

export const Card: React.FC<{className?:string}> = ({children, className=''}) => {
  return <div className={`bg-white border rounded-md p-4 shadow-sm ${className}`}>{children}</div>
}

export default Card
